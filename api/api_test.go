package api_test

import (
	"testing"

	"github.com/simples-apps/mock-proxy-service/api"
)

func TestNovoServidorRetornaAppFiber(t *testing.T) {
	app := api.NovoServidor()
	if app == nil {
		t.Fatal("NovoServidor() retornou nil")
	}
}
