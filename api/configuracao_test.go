package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/api"
	"github.com/simples-apps/mock-proxy-service/infraestrutura"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
)

func novoServidorTeste(t *testing.T) (*fiber.App, *ent.Client) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_fk=1", t.Name())
	t.Setenv("DB_MODE", "local")
	t.Setenv("DB_DSN", dsn)

	cliente, err := infraestrutura.NovoCliente(context.Background())
	if err != nil {
		t.Fatalf("erro ao criar cliente SQLite em memoria: %v", err)
	}
	t.Cleanup(func() { _ = cliente.Close() })

	return api.NovoServidorComCliente(cliente), cliente
}

func fazerRequisicao(t *testing.T, app *fiber.App, metodo, caminho string, corpo any) *http.Response {
	t.Helper()
	var reader io.Reader
	if corpo != nil {
		b, err := json.Marshal(corpo)
		if err != nil {
			t.Fatalf("erro ao serializar corpo: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(metodo, caminho, reader)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("erro na requisicao %s %s: %v", metodo, caminho, err)
	}
	return resp
}

func TestConfiguracaoGlobal(t *testing.T) {
	app, _ := novoServidorTeste(t)

	// GET inicial retorna padrão hibrido
	resp := fazerRequisicao(t, app, "GET", "/api/v1/configuracao", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", resp.StatusCode)
	}
	var cfg api.ConfiguracaoGlobalDTO
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}
	if cfg.Modo != "hibrido" {
		t.Errorf("esperado modo hibrido, obtido %q", cfg.Modo)
	}

	// PUT atualiza para mock
	resp = fazerRequisicao(t, app, "PUT", "/api/v1/configuracao", map[string]string{"modo": "mock"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}
	if cfg.Modo != "mock" {
		t.Errorf("esperado modo mock, obtido %q", cfg.Modo)
	}

	// PUT com modo inválido retorna 400
	resp = fazerRequisicao(t, app, "PUT", "/api/v1/configuracao", map[string]string{"modo": "invalido"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400 para modo invalido, obtido %d", resp.StatusCode)
	}
}

func TestCRUDIntegracoes(t *testing.T) {
	app, _ := novoServidorTeste(t)

	// Validação de campos obrigatórios
	resp := fazerRequisicao(t, app, "POST", "/api/v1/integracoes", map[string]any{"chave": "pagamentos"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400 sem url_base, obtido %d", resp.StatusCode)
	}

	resp = fazerRequisicao(t, app, "POST", "/api/v1/integracoes", map[string]any{"url_base": "https://api.exemplo.com"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400 sem chave, obtido %d", resp.StatusCode)
	}

	// POST cria nova Integração
	payload := map[string]any{
		"chave":    "pagamentos",
		"url_base": "https://api.pagamentos.com",
		"modo":     "hibrido",
		"circuit_breaker": map[string]any{
			"limiar_falhas":              3,
			"janela_segundos":            60,
			"tempo_recuperacao_segundos": 30,
		},
		"mock_padrao": map[string]any{
			"status":      503,
			"headers":     map[string]string{"Content-Type": "application/json"},
			"body":        `{"erro":"indisponivel"}`,
			"latencia_ms": 10,
		},
	}
	resp = fazerRequisicao(t, app, "POST", "/api/v1/integracoes", payload)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("esperado 201, obtido %d", resp.StatusCode)
	}
	var criada api.IntegracaoDTO
	if err := json.NewDecoder(resp.Body).Decode(&criada); err != nil {
		t.Fatalf("erro ao decodificar integracao criada: %v", err)
	}
	if criada.ID == 0 || criada.Chave != "pagamentos" {
		t.Fatalf("integracao criada invalida: %+v", criada)
	}

	// Chave duplicada retorna 409
	resp = fazerRequisicao(t, app, "POST", "/api/v1/integracoes", payload)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("esperado 409 para chave duplicada, obtido %d", resp.StatusCode)
	}

	// GET lista integrações
	resp = fazerRequisicao(t, app, "GET", "/api/v1/integracoes", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", resp.StatusCode)
	}
	var lista []api.IntegracaoDTO
	if err := json.NewDecoder(resp.Body).Decode(&lista); err != nil {
		t.Fatalf("erro ao decodificar lista: %v", err)
	}
	if len(lista) != 1 || lista[0].Chave != "pagamentos" {
		t.Fatalf("lista inesperada: %+v", lista)
	}

	// GET por ID
	resp = fazerRequisicao(t, app, "GET", fmt.Sprintf("/api/v1/integracoes/%d", criada.ID), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", resp.StatusCode)
	}

	// PUT atualiza integração
	updatePayload := map[string]any{
		"url_base": "https://api-v2.pagamentos.com",
		"modo":     "mock",
	}
	resp = fazerRequisicao(t, app, "PUT", fmt.Sprintf("/api/v1/integracoes/%d", criada.ID), updatePayload)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", resp.StatusCode)
	}
	var atualizada api.IntegracaoDTO
	if err := json.NewDecoder(resp.Body).Decode(&atualizada); err != nil {
		t.Fatalf("erro ao decodificar atualizada: %v", err)
	}
	if atualizada.URLBase != "https://api-v2.pagamentos.com" || atualizada.Modo == nil || *atualizada.Modo != "mock" {
		t.Fatalf("integracao nao foi atualizada corretamente: %+v", atualizada)
	}

	// DELETE remove integração
	resp = fazerRequisicao(t, app, "DELETE", fmt.Sprintf("/api/v1/integracoes/%d", criada.ID), nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("esperado 204, obtido %d", resp.StatusCode)
	}

	// GET após remoção retorna 404
	resp = fazerRequisicao(t, app, "GET", fmt.Sprintf("/api/v1/integracoes/%d", criada.ID), nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("esperado 404 apos delete, obtido %d", resp.StatusCode)
	}
}
