package api_test

import (
	"net/http/httptest"
	"testing"

	"github.com/simples-apps/mock-proxy-service/api"
)

func TestRotaRaizRetorna200(t *testing.T) {
	app := api.NovoServidor()

	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("erro ao testar servidor: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("esperado status 200, obtido %d", resp.StatusCode)
	}
}
