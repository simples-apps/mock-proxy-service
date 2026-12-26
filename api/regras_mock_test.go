package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/simples-apps/mock-proxy-service/api"
)

func TestCRUDRegrasMock(t *testing.T) {
	app, _ := novoServidorTeste(t)

	// Cria integração primeiro
	resp := fazerRequisicao(t, app, "POST", "/api/v1/integracoes", map[string]any{
		"chave":    "pedidos",
		"url_base": "https://api.pedidos.com",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("esperado 201 ao criar integracao, obtido %d", resp.StatusCode)
	}
	var it api.IntegracaoDTO
	_ = json.NewDecoder(resp.Body).Decode(&it)

	baseURL := fmt.Sprintf("/api/v1/integracoes/%d/regras-mock", it.ID)

	// Validação: sem nome
	resp = fazerRequisicao(t, app, "POST", baseURL, map[string]any{
		"resposta": map[string]any{"status": 200, "body": "ok"},
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400 sem nome, obtido %d", resp.StatusCode)
	}

	// Validação: sem resposta
	resp = fazerRequisicao(t, app, "POST", baseURL, map[string]any{
		"nome": "sem resposta",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400 sem resposta, obtido %d", resp.StatusCode)
	}

	// POST cria regra mock
	payload := map[string]any{
		"nome": "Pedido aprovado",
		"criterios": map[string]any{
			"metodo": "GET",
			"path":   "/pedidos/*",
		},
		"resposta": map[string]any{
			"status":      200,
			"headers":     map[string]string{"Content-Type": "application/json"},
			"body":        `{"status":"aprovado"}`,
			"latencia_ms": 50,
		},
	}
	resp = fazerRequisicao(t, app, "POST", baseURL, payload)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("esperado 201 ao criar regra mock, obtido %d", resp.StatusCode)
	}
	var criada api.RegraMockDTO
	if err := json.NewDecoder(resp.Body).Decode(&criada); err != nil {
		t.Fatalf("erro ao decodificar regra criada: %v", err)
	}
	if criada.ID == 0 || !criada.Ativo || criada.Nome != "Pedido aprovado" {
		t.Fatalf("regra criada inesperada: %+v", criada)
	}

	// GET lista regras
	resp = fazerRequisicao(t, app, "GET", baseURL, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200 ao listar regras, obtido %d", resp.StatusCode)
	}
	var lista []api.RegraMockDTO
	_ = json.NewDecoder(resp.Body).Decode(&lista)
	if len(lista) != 1 || lista[0].ID != criada.ID {
		t.Fatalf("lista de regras inesperada: %+v", lista)
	}

	// GET por ID
	regraURL := fmt.Sprintf("%s/%d", baseURL, criada.ID)
	resp = fazerRequisicao(t, app, "GET", regraURL, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200 ao buscar regra, obtido %d", resp.StatusCode)
	}

	// PATCH desativar
	resp = fazerRequisicao(t, app, "PATCH", regraURL+"/desativar", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200 ao desativar, obtido %d", resp.StatusCode)
	}
	var desativada api.RegraMockDTO
	_ = json.NewDecoder(resp.Body).Decode(&desativada)
	if desativada.Ativo {
		t.Fatal("esperado regra inativa apos desativar")
	}

	// PATCH ativar
	resp = fazerRequisicao(t, app, "PATCH", regraURL+"/ativar", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200 ao ativar, obtido %d", resp.StatusCode)
	}
	var ativada api.RegraMockDTO
	_ = json.NewDecoder(resp.Body).Decode(&ativada)
	if !ativada.Ativo {
		t.Fatal("esperado regra ativa apos ativar")
	}

	// PUT atualiza regra
	resp = fazerRequisicao(t, app, "PUT", regraURL, map[string]any{
		"nome": "Pedido pendente",
		"resposta": map[string]any{
			"status": 202,
			"body":   `{"status":"pendente"}`,
		},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200 ao atualizar regra, obtido %d", resp.StatusCode)
	}
	var atualizada api.RegraMockDTO
	_ = json.NewDecoder(resp.Body).Decode(&atualizada)
	if atualizada.Nome != "Pedido pendente" || atualizada.Resposta.Status != 202 {
		t.Fatalf("regra nao atualizada corretamente: %+v", atualizada)
	}

	// DELETE remove regra
	resp = fazerRequisicao(t, app, "DELETE", regraURL, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("esperado 204 ao remover regra, obtido %d", resp.StatusCode)
	}

	resp = fazerRequisicao(t, app, "GET", regraURL, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("esperado 404 apos remover regra, obtido %d", resp.StatusCode)
	}
}
