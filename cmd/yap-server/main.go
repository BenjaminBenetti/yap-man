// Command yap-server receives recordings from the desktop app and returns text.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/access"
	"github.com/BenjaminBenetti/yap-man/internal/chat"
	"github.com/BenjaminBenetti/yap-man/internal/cleanup"
	"github.com/BenjaminBenetti/yap-man/internal/dictation"
	"github.com/BenjaminBenetti/yap-man/internal/edit"
	"github.com/BenjaminBenetti/yap-man/internal/openai"
	"github.com/BenjaminBenetti/yap-man/internal/server"
	"github.com/BenjaminBenetti/yap-man/internal/serverconfig"
	"github.com/BenjaminBenetti/yap-man/internal/speech"
	"github.com/BenjaminBenetti/yap-man/internal/version"
)

// main serves until it is told to stop. "yap-server health" asks a running
// server whether it is well, for the container's health check.
func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	config, err := serverconfig.Load(os.LookupEnv)
	if err == nil {
		if len(os.Args) == 2 && os.Args[1] == "health" {
			err = checkHealth(config.Listen)
		} else {
			err = serve(config, log)
		}
	}
	if err != nil {
		log.Error("yap-server stopped", "error", err)
		os.Exit(1)
	}
}

// serve runs the API until the process is told to stop, then lets the
// dictations in progress finish.
func serve(config serverconfig.Config, log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	gate := access.NewGate(access.Options{
		Key:     config.Key,
		Proxies: config.TrustedProxies,
		Limits:  access.Limits{WrongKeys: config.WrongKeys, Ban: config.Ban},
	}, log)
	service, editor := newService(config, log)
	httpServer := &http.Server{
		Addr:              config.Listen,
		Handler:           server.NewHandler(service, speech.NewTurnJudge(newAPI(config.Speech)), editor, gate, config.MaxAudioBytes, log),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- httpServer.ListenAndServe() }()
	log.Info("yap-server is listening", "version", version.Version, "address", config.Listen, "cleanup", config.Cleanup.URL != "")
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	grace, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return httpServer.Shutdown(grace)
}

// newService connects the dictation service and the editor to the configured
// APIs. Without a language model there is no editor.
func newService(config serverconfig.Config, log *slog.Logger) (*dictation.Service, server.Editor) {
	transcriber := speech.NewTranscriber(newAPI(config.Speech), config.Speech.Model, config.Language)
	if config.Cleanup.URL == "" {
		return dictation.NewService(transcriber, nil, log), nil
	}
	model := chat.NewModel(newAPI(config.Cleanup), config.Cleanup.Model, config.Reasoning)
	return dictation.NewService(transcriber, cleanup.NewCleaner(model), log), edit.NewEditor(model)
}

// newAPI returns a client for one configured API.
func newAPI(api serverconfig.API) *openai.Client {
	return openai.NewClient(api.URL, api.Key, &http.Client{Timeout: api.Timeout})
}

// checkHealth asks the server listening on this machine whether it is well.
func checkHealth(listen string) error {
	_, port, err := net.SplitHostPort(listen)
	if err != nil {
		return err
	}
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort("127.0.0.1", port) + "/health")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return errors.New(fmt.Sprint("health answered ", resp.StatusCode))
	}
	return nil
}
