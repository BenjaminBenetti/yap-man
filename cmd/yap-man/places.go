package main

import (
	"net/http"

	"github.com/BenjaminBenetti/yap-man/internal/local"
	"github.com/BenjaminBenetti/yap-man/internal/route"
	"github.com/BenjaminBenetti/yap-man/internal/serverclient"
)

// places is everything that can turn speech into text: the server, and the
// models here in each size.
type places struct {
	server *serverclient.Client
	here   map[local.Size]*local.Server
}

// newPlaces returns the places. The models here are not loaded yet.
func newPlaces() (*places, error) {
	all := &places{
		server: serverclient.New(connection, &http.Client{Timeout: dictationTimeout}),
		here:   map[local.Size]*local.Server{},
	}
	for _, size := range []local.Size{local.Normal, local.Small} {
		home, err := local.DefaultHome(size)
		if err != nil {
			return nil, err
		}
		all.here[size] = newLocalServer(home)
	}
	return all, nil
}

// pick returns the one that the settings name now.
func (p *places) pick() route.Dictator {
	config, err := settings()
	if err != nil || !config.Local {
		return p.server
	}
	return p.here[sizeFor(config.Small)]
}

// close stops the models here.
func (p *places) close() {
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
