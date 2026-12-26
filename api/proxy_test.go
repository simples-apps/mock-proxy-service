package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/integracao"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

func TestProxyChaveNaoEncontrada(t *testing.T) {
	app, _ := novoServidorTeste(t)

	resp := fazerRequisicao(t, app, "GET", "/inexistente/qualquer", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("esperado 404 para chave inexistente, obtido %d", resp.StatusCode)
	}
}

func TestProxyModoReal(t *testing.T) {
	var recebeuHeader string
	var recebeuBody string
	var recebeuPath string
	var recebeuMetodo string

	real := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recebeuMetodo = r.Method
		recebeuPath = r.URL.Path
		recebeuHeader = r.Header.Get("X-Teste")
		b, _ := io.ReadAll(r.Body)
		recebeuBody = string(b)
		w.Header().Set("X-Upstream", "ok")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"origem":"real"}`))
	}))
	defer real.Close()

	app, cliente := novoServidorTeste(t)
	ctx := context.Background()

	modo := integracao.ModoReal
	it, err := cliente.Integracao.Create().
		SetChave("real-api").
		SetURLBase(real.URL).
		SetModo(modo).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar integracao: %v", err)
	}

	// Mesmo com regra mock cadastrada, modo real deve ignorá-la
	respJSON, _ := json.Marshal(nucleo.RespostaMock{Status: 200, Body: `{"origem":"mock"}`})
	_, err = cliente.RegraMock.Create().
		SetNome("regra ignorada").
		SetAtivo(true).
		SetResposta(respJSON).
		SetIntegracao(it).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar regra mock: %v", err)
	}

	req := httptest.NewRequest("POST", "/real-api/v1/pedidos", strings.NewReader(`{"item":1}`))
	req.Header.Set("X-Teste", "valor-123")
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("erro no proxy: %v", err)
	}
	corpo, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("esperado 201, obtido %d", resp.StatusCode)
	}
	if string(corpo) != `{"origem":"real"}` {
		t.Fatalf("esperado resposta real, obtido %s", corpo)
	}
	if recebeuMetodo != "POST" || recebeuPath != "/v1/pedidos" || recebeuHeader != "valor-123" || recebeuBody != `{"item":1}` {
		t.Fatalf("dados encaminhados inesperados: metodo=%s path=%s header=%s body=%s", recebeuMetodo, recebeuPath, recebeuHeader, recebeuBody)
	}
	if resp.Header.Get("X-Upstream") != "ok" {
		t.Fatalf("header da resposta real nao propagado")
	}
}

func TestProxyModoMockComLatencia(t *testing.T) {
	app, cliente := novoServidorTeste(t)
	ctx := context.Background()

	modo := integracao.ModoMock
	it, err := cliente.Integracao.Create().
		SetChave("mock-api").
		SetURLBase("http://nao-deve-ser-chamado.invalid").
		SetModo(modo).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar integracao: %v", err)
	}

	critJSON, _ := json.Marshal(nucleo.CriterioMatch{Metodo: "GET", Path: "/clientes/*"})
	respJSON, _ := json.Marshal(nucleo.RespostaMock{
		Status:     200,
		Headers:    map[string]string{"X-Mock": "sim"},
		Body:       `{"mock":true}`,
		LatenciaMs: 40,
	})
	_, err = cliente.RegraMock.Create().
		SetNome("cliente mock").
		SetAtivo(true).
		SetCriterios(critJSON).
		SetResposta(respJSON).
		SetIntegracao(it).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar regra mock: %v", err)
	}

	inicio := time.Now()
	resp := fazerRequisicao(t, app, "GET", "/mock-api/clientes/42", nil)
	duracao := time.Since(inicio)
	corpo, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("esperado 200, obtido %d", resp.StatusCode)
	}
	if string(corpo) != `{"mock":true}` {
		t.Fatalf("esperado body mock, obtido %s", corpo)
	}
	if resp.Header.Get("X-Mock") != "sim" {
		t.Fatalf("esperado header X-Mock=sim")
	}
	if duracao < 35*time.Millisecond {
		t.Fatalf("latencia_ms nao foi respeitada: duracao=%v", duracao)
	}

	// Sem match no modo mock retorna 404
	resp404 := fazerRequisicao(t, app, "GET", "/mock-api/outro", nil)
	if resp404.StatusCode != http.StatusNotFound {
		t.Fatalf("esperado 404 sem match no modo mock, obtido %d", resp404.StatusCode)
	}
}

func TestProxyModoHibridoECircuitBreaker(t *testing.T) {
	var chamadasReal atomic.Int32
	real := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamadasReal.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"erro":"falha-real"}`))
	}))
	defer real.Close()

	app, cliente := novoServidorTeste(t)
	ctx := context.Background()

	cbBytes, _ := json.Marshal(nucleo.ConfigCircuitBreaker{
		LimiarFalhas:             2,
		JanelaSegundos:           60,
		TempoRecuperacaoSegundos: 30,
	})
	mpBytes, _ := json.Marshal(nucleo.RespostaMock{
		Status: 503,
		Body:   `{"fallback":"mock-padrao"}`,
	})
	modo := integracao.ModoHibrido

	itComFallback, err := cliente.Integracao.Create().
		SetChave("cb-com-padrao").
		SetURLBase(real.URL).
		SetModo(modo).
		SetCircuitBreaker(cbBytes).
		SetMockPadrao(mpBytes).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar integracao com fallback: %v", err)
	}

	critJSON, _ := json.Marshal(nucleo.CriterioMatch{Metodo: "GET", Path: "/especial"})
	respJSON, _ := json.Marshal(nucleo.RespostaMock{Status: 200, Body: `{"regra":"especial"}`})
	_, err = cliente.RegraMock.Create().
		SetNome("regra especial").
		SetAtivo(true).
		SetCriterios(critJSON).
		SetResposta(respJSON).
		SetIntegracao(itComFallback).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar regra especial: %v", err)
	}

	// 2 falhas reais abrem o circuito
	fazerRequisicao(t, app, "GET", "/cb-com-padrao/normal", nil)
	fazerRequisicao(t, app, "GET", "/cb-com-padrao/normal", nil)
	if chamadasReal.Load() != 2 {
		t.Fatalf("esperado 2 chamadas reais, obtido %d", chamadasReal.Load())
	}

	// Circuito aberto + sem match + Mock Padrão -> retorna Mock Padrão sem chamar integração real
	resp := fazerRequisicao(t, app, "GET", "/cb-com-padrao/normal", nil)
	corpo, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 503 || string(corpo) != `{"fallback":"mock-padrao"}` {
		t.Fatalf("esperado mock padrao (503), obtido %d %s", resp.StatusCode, corpo)
	}
	if chamadasReal.Load() != 2 {
		t.Fatalf("nao deveria chamar integracao real com circuito aberto, total=%d", chamadasReal.Load())
	}

	// Circuito aberto + match de Regra Mock -> retorna Resposta Mock da regra
	resp = fazerRequisicao(t, app, "GET", "/cb-com-padrao/especial", nil)
	corpo, _ = io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(corpo) != `{"regra":"especial"}` {
		t.Fatalf("esperado regra especial (200), obtido %d %s", resp.StatusCode, corpo)
	}

	// Integração SEM Mock Padrão -> não abre o circuito, continua encaminhando para real
	itSemPadrao, err := cliente.Integracao.Create().
		SetChave("cb-sem-padrao").
		SetURLBase(real.URL).
		SetModo(modo).
		SetCircuitBreaker(cbBytes).
		Save(ctx)
	if err != nil {
		t.Fatalf("erro ao criar integracao sem fallback: %v", err)
	}

	antes := chamadasReal.Load()
	fazerRequisicao(t, app, "GET", "/cb-sem-padrao/teste", nil)
	fazerRequisicao(t, app, "GET", "/cb-sem-padrao/teste", nil)
	fazerRequisicao(t, app, "GET", "/cb-sem-padrao/teste", nil)
	if chamadasReal.Load()-antes != 3 {
		t.Fatalf("sem Mock Padrao o circuito nao deveria abrir; esperado 3 chamadas reais, obtido %d", chamadasReal.Load()-antes)
	}

	// Ao cadastrar Mock Padrão depois, o circuito não pode já estar aberto
	if _, err := itSemPadrao.Update().SetMockPadrao(mpBytes).Save(ctx); err != nil {
		t.Fatalf("erro ao adicionar mock padrao: %v", err)
	}
	antes = chamadasReal.Load()
	fazerRequisicao(t, app, "GET", "/cb-sem-padrao/teste", nil)
	if chamadasReal.Load()-antes != 1 {
		t.Fatalf("apos adicionar Mock Padrao o circuito deveria iniciar fechado; esperado 1 chamada real, obtido %d", chamadasReal.Load()-antes)
	}
}
