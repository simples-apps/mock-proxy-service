package api_test

import (
	"net/http/httptest"
	"testing"

	"github.com/simples-apps/mock-proxy-service/api"
)

func TestRotaRaizRetorna200(t *testing.T) {
	servidor := api.NovoServidor()
	api.RegistrarRotaRaiz(servidor)

	solicitacao := httptest.NewRequest("GET", "/", nil)
	resposta, erro := servidor.Test(solicitacao)
	if erro != nil {
		t.Fatalf("erro ao testar servidor: %v", erro)
	}
	if resposta.StatusCode != 200 {
		t.Errorf("esperado status 200, obtido %d", resposta.StatusCode)
	}
}
