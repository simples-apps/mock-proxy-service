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
	html := string(corpo)
	if !strings.Contains(html, "<html") {
		t.Errorf("esperado corpo HTML, obtido: %s", html)
	}
	if !strings.Contains(html, "/ui/static/logo.jpg") {
		t.Error("esperado referencia a logo do Simples Apps no HTML")
	}
	if !strings.Contains(html, "data-set-theme=\"system\"") || !strings.Contains(html, "id=\"modal-form\"") || !strings.Contains(html, "id=\"modal-confirm\"") {
		t.Error("esperado seletor de tema e modais <dialog> no HTML")
	}
}

func TestLogoSimplesAppsServida(t *testing.T) {
	app := api.NovoServidor()
	ui.RegistrarRotas(app)

	req := httptest.NewRequest("GET", "/ui/static/logo.jpg", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("erro ao buscar logo: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("esperado 200 para logo, obtido %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "image/jpeg") {
		t.Errorf("esperado Content-Type image/jpeg, obtido %q", ct)
	}
	dados, _ := io.ReadAll(resp.Body)
	if len(dados) == 0 {
		t.Error("esperado bytes da logo embutida")
	}
}
