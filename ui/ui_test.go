package ui_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/ui"
)

func TestRotaRaizComUIRetornaHTML(t *testing.T) {
	app := fiber.New()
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
