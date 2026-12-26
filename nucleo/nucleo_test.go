package nucleo_test

import (
	"testing"
	"time"

	"github.com/simples-apps/mock-proxy-service/nucleo"
)

func TestResolverModo(t *testing.T) {
	modoReal := nucleo.ModoReal
	modoMock := nucleo.ModoMock
	modoInvalido := nucleo.Modo("invalido")

	casos := []struct {
		nome           string
		global         nucleo.Modo
		integracao     *nucleo.Modo
		esperado       nucleo.Modo
	}{
		{"sem modo na integracao usa global hibrido", nucleo.ModoHibrido, nil, nucleo.ModoHibrido},
		{"sem modo na integracao usa global mock", nucleo.ModoMock, nil, nucleo.ModoMock},
		{"modo da integracao sobrescreve global", nucleo.ModoHibrido, &modoMock, nucleo.ModoMock},
		{"modo real da integracao sobrescreve global mock", nucleo.ModoMock, &modoReal, nucleo.ModoReal},
		{"modo invalido na integracao faz fallback para global", nucleo.ModoHibrido, &modoInvalido, nucleo.ModoHibrido},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			obtido := nucleo.ResolverModo(c.global, c.integracao)
			if obtido != c.esperado {
				t.Errorf("esperado %q, obtido %q", c.esperado, obtido)
			}
		})
	}
}

func TestValidarModo(t *testing.T) {
	if !nucleo.ValidarModo(nucleo.ModoReal) || !nucleo.ValidarModo(nucleo.ModoMock) || !nucleo.ValidarModo(nucleo.ModoHibrido) {
		t.Error("modos validos deveriam ser aceitos")
	}
	if nucleo.ValidarModo("invalido") || nucleo.ValidarModo("") {
		t.Error("modos invalidos deveriam ser rejeitados")
	}
}

func TestAvaliarRegras(t *testing.T) {
	regras := []nucleo.RegraMock{
		{
			ID:    1,
			Nome:  "Regra inativa",
			Ativo: false,
			Criterios: &nucleo.CriterioMatch{
				Metodo: "GET",
				Path:   "/usuarios/*",
			},
			Resposta: nucleo.RespostaMock{Status: 200, Body: "inativa"},
		},
		{
			ID:    2,
			Nome:  "POST pagamento com valor e header",
			Ativo: true,
			Criterios: &nucleo.CriterioMatch{
				Metodo: "POST",
				Path:   "/pagamentos/**",
				Headers: map[string]string{
					"X-Tenant": "acme",
				},
				Body: map[string]any{
					"$.cliente.tipo":   "vip",
					"$.itens[0].sku":   "SKU-1",
					"$.valor":          float64(100),
				},
			},
			Resposta: nucleo.RespostaMock{Status: 201, Body: `{"status":"aprovado"}`},
		},
		{
			ID:    3,
			Nome:  "GET qualquer usuario",
			Ativo: true,
			Criterios: &nucleo.CriterioMatch{
				Metodo: "GET",
				Path:   "/usuarios/*",
			},
			Resposta: nucleo.RespostaMock{Status: 200, Body: `{"id":1}`},
		},
		{
			ID:        4,
			Nome:      "Catch-all sem criterios",
			Ativo:     true,
			Criterios: nil,
			Resposta:  nucleo.RespostaMock{Status: 202, Body: "catch-all"},
		},
	}

	t.Run("primeira regra ativa com todos criterios satisfeitos vence", func(t *testing.T) {
		req := nucleo.Requisicao{
			Metodo:  "POST",
			Path:    "/pagamentos/v1/cartao",
			Headers: map[string]string{"x-tenant": "acme", "Content-Type": "application/json"},
			Body:    []byte(`{"cliente":{"tipo":"vip"},"itens":[{"sku":"SKU-1"}],"valor":100}`),
		}
		regra, ok := nucleo.AvaliarRegras(regras, req)
		if !ok || regra.ID != 2 {
			t.Fatalf("esperado regra ID 2, obtido ok=%v regra=%+v", ok, regra)
		}
	})

	t.Run("ignora regra inativa e seleciona proxima com match", func(t *testing.T) {
		req := nucleo.Requisicao{
			Metodo: "GET",
			Path:   "/usuarios/42",
		}
		regra, ok := nucleo.AvaliarRegras(regras, req)
		if !ok || regra.ID != 3 {
			t.Fatalf("esperado regra ID 3, obtido ok=%v regra=%+v", ok, regra)
		}
	})

	t.Run("falha em um criterio (header diferente) cai para regra seguinte sem criterios", func(t *testing.T) {
		req := nucleo.Requisicao{
			Metodo:  "POST",
			Path:    "/pagamentos/v1/cartao",
			Headers: map[string]string{"X-Tenant": "outro"},
			Body:    []byte(`{"cliente":{"tipo":"vip"},"itens":[{"sku":"SKU-1"}],"valor":100}`),
		}
		regra, ok := nucleo.AvaliarRegras(regras, req)
		if !ok || regra.ID != 4 {
			t.Fatalf("esperado regra ID 4, obtido ok=%v regra=%+v", ok, regra)
		}
	})

	t.Run("nenhuma regra bate quando nao ha match", func(t *testing.T) {
		regrasEstritas := regras[:3]
		req := nucleo.Requisicao{
			Metodo: "DELETE",
			Path:   "/usuarios/42",
		}
		if _, ok := nucleo.AvaliarRegras(regrasEstritas, req); ok {
			t.Fatal("nao deveria haver match")
		}
	})
}

func TestCircuitBreakerEstados(t *testing.T) {
	base := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	cb := nucleo.NovoCircuitBreaker(nucleo.ConfigCircuitBreaker{
		LimiarFalhas:             3,
		JanelaSegundos:           60,
		TempoRecuperacaoSegundos: 30,
	})

	// Duas falhas não abrem o circuito
	cb.RegistrarFalha(base)
	cb.RegistrarFalha(base.Add(10 * time.Second))
	if cb.EstaAberto(base.Add(15 * time.Second)) {
		t.Fatal("circuito nao deveria abrir com apenas 2 falhas")
	}

	// Falha fora da janela não soma com a primeira
	cb.RegistrarFalha(base.Add(65 * time.Second))
	if cb.EstaAberto(base.Add(66 * time.Second)) {
		t.Fatal("circuito nao deveria abrir com primeira falha fora da janela")
	}

	// Mais uma falha dentro da janela (10s, 65s, 67s => 3 falhas em 57s) abre
	cb.RegistrarFalha(base.Add(67 * time.Second))
	if !cb.EstaAberto(base.Add(68 * time.Second)) {
		t.Fatal("circuito deveria estar aberto apos atingir limiar dentro da janela")
	}

	// Após tempo_recuperacao_segundos entra em half-open e permite tentativa
	tHalfOpen := base.Add(98 * time.Second)
	if cb.EstaAberto(tHalfOpen) {
		t.Fatal("circuito deveria estar em half-open apos tempo de recuperacao")
	}

	// Falha em half-open reabre imediatamente
	cb.RegistrarFalha(tHalfOpen)
	if !cb.EstaAberto(tHalfOpen.Add(1 * time.Second)) {
		t.Fatal("falha em half-open deveria reabrir o circuito")
	}

	// Após novo tempo de recuperação, sucesso fecha o circuito
	tRecuperacao2 := tHalfOpen.Add(31 * time.Second)
	if cb.EstaAberto(tRecuperacao2) {
		t.Fatal("circuito deveria permitir tentativa em half-open novamente")
	}
	cb.RegistrarSucesso()
	if cb.EstaAberto(tRecuperacao2.Add(1 * time.Second)) {
		t.Fatal("sucesso em half-open deveria fechar o circuito")
	}
}

func TestDecidirAcao(t *testing.T) {
	agora := time.Now()
	regra := nucleo.RegraMock{
		ID:        1,
		Nome:      "Mock especifico",
		Ativo:     true,
		Criterios: &nucleo.CriterioMatch{Metodo: "GET", Path: "/pedidos"},
		Resposta:  nucleo.RespostaMock{Status: 200, Body: "regra"},
	}
	mockPadrao := &nucleo.RespostaMock{Status: 503, Body: "padrao"}

	cbAberto := nucleo.NovoCircuitBreaker(nucleo.ConfigCircuitBreaker{
		LimiarFalhas:             1,
		JanelaSegundos:           60,
		TempoRecuperacaoSegundos: 30,
	})
	cbAberto.RegistrarFalha(agora)

	reqComMatch := nucleo.Requisicao{Metodo: "GET", Path: "/pedidos"}
	reqSemMatch := nucleo.Requisicao{Metodo: "GET", Path: "/clientes"}

	t.Run("modo real ignora mocks e circuit breaker", func(t *testing.T) {
		dec := nucleo.DecidirAcao(nucleo.ModoReal, []nucleo.RegraMock{regra}, reqComMatch, cbAberto, mockPadrao, agora)
		if dec.Tipo != nucleo.AcaoReal {
			t.Fatalf("esperado AcaoReal, obtido %v", dec.Tipo)
		}
	})

	t.Run("modo mock retorna regra com match", func(t *testing.T) {
		dec := nucleo.DecidirAcao(nucleo.ModoMock, []nucleo.RegraMock{regra}, reqComMatch, nil, nil, agora)
		if dec.Tipo != nucleo.AcaoMock || dec.Resposta.Body != "regra" {
			t.Fatalf("esperado AcaoMock(regra), obtido %+v", dec)
		}
	})

	t.Run("modo mock sem match retorna 404", func(t *testing.T) {
		dec := nucleo.DecidirAcao(nucleo.ModoMock, []nucleo.RegraMock{regra}, reqSemMatch, nil, nil, agora)
		if dec.Tipo != nucleo.AcaoNaoEncontrado {
			t.Fatalf("esperado AcaoNaoEncontrado, obtido %v", dec.Tipo)
		}
	})

	t.Run("circuito aberto com match de regra retorna resposta da regra", func(t *testing.T) {
		dec := nucleo.DecidirAcao(nucleo.ModoHibrido, []nucleo.RegraMock{regra}, reqComMatch, cbAberto, mockPadrao, agora)
		if dec.Tipo != nucleo.AcaoMock || dec.Resposta.Body != "regra" {
			t.Fatalf("esperado AcaoMock(regra), obtido %+v", dec)
		}
	})

	t.Run("circuito aberto sem match com mock padrao retorna mock padrao", func(t *testing.T) {
		dec := nucleo.DecidirAcao(nucleo.ModoHibrido, []nucleo.RegraMock{regra}, reqSemMatch, cbAberto, mockPadrao, agora)
		if dec.Tipo != nucleo.AcaoMock || dec.Resposta.Body != "padrao" {
			t.Fatalf("esperado AcaoMock(padrao), obtido %+v", dec)
		}
	})

	t.Run("circuito aberto sem match e sem mock padrao continua na integracao real", func(t *testing.T) {
		dec := nucleo.DecidirAcao(nucleo.ModoHibrido, []nucleo.RegraMock{regra}, reqSemMatch, cbAberto, nil, agora)
		if dec.Tipo != nucleo.AcaoReal {
			t.Fatalf("esperado AcaoReal, obtido %v", dec.Tipo)
		}
	})
}
