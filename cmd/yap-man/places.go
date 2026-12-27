package main

import (
	"net/http"
	"sync"

	"github.com/BenjaminBenetti/yap-man/internal/clientconfig"
	"github.com/BenjaminBenetti/yap-man/internal/local"
	"github.com/BenjaminBenetti/yap-man/internal/route"
	"github.com/BenjaminBenetti/yap-man/internal/serverclient"
)

// place is one way to run the models here.
type place struct {
	size   local.Size
	device string
}

// placeFor returns the place that the settings stand for.
func placeFor(config clientconfig.Config) place {
	return place{size: sizeFor(config.Small), device: config.Device}
}

// places is everything that can turn speech into text: the server, and the
// models here in each way that was asked for.
type places struct {
	server *serverclient.Client

	mu   sync.Mutex
	here map[place]*local.Server
}

// newPlaces returns the places. No models are loaded yet.
func newPlaces() *places {
	return &places{
		server: serverclient.New(connection, &http.Client{Timeout: dictationTimeout}),
		here:   map[place]*local.Server{},
	}
}

// pick returns the one that the settings name now.
func (p *places) pick() route.Dictator {
	config, err := settings()
	if err != nil || !config.Local {
		return p.server
	}
	wanted := placeFor(config)
	home, err := local.DefaultHome(wanted.size)
	if err != nil {
		return p.server
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.here[wanted] == nil {
		p.here[wanted] = newLocalServer(home, wanted.device)
	}
	return p.here[wanted]
}

// close stops the models here.
func (p *places) close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, server := range p.here {
		server.Close()
	}
}

// sizeFor returns the size of the models that a setting stands for.
func sizeFor(small bool) local.Size {
	if small {
		return local.Small
	}
	return local.Normal
}
