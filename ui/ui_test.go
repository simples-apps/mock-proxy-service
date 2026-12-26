package ui_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/simples-apps/mock-proxy-service/api"
	"github.com/simples-apps/mock-proxy-service/ui"
)

// TestModoUIRotaRaizRetornaHTML verifica o comportamento combinado api+ui:
// com RegistrarRotas aplicado ao servidor, GET / deve retornar 200 com HTML.
func TestModoUIRotaRaizRetornaHTML(t *testing.T) {
	app := api.NovoServidor()
	ui.RegistrarRotas(app)

	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("erro ao testar servidor: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("esperado status 200, obtido %d", resp.StatusCode)
	}

	corpo, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(corpo), "<html") {
		t.Errorf("esperado corpo HTML, obtido: %s", string(corpo))
	}
}
