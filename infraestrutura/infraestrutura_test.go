package infraestrutura_test

import (
	"context"
	"testing"

	"github.com/simples-apps/mock-proxy-service/infraestrutura"
)

func TestNovoClienteModoLocal(t *testing.T) {
	t.Setenv("DB_MODE", "local")
	t.Setenv("DB_DSN", "file::memory:?cache=shared&_fk=1")

	cliente, erro := infraestrutura.NovoCliente(context.Background())
	if erro != nil {
		t.Fatalf("esperava cliente sem erro, obteve: %v", erro)
	}
	defer cliente.Close()
}

func TestNovoClienteCriaTabelasConfiguracaoGlobal(t *testing.T) {
	t.Setenv("DB_MODE", "local")
	t.Setenv("DB_DSN", "file::memory:?cache=shared&_fk=1")

	cliente, erro := infraestrutura.NovoCliente(context.Background())
	if erro != nil {
		t.Fatalf("erro ao criar cliente: %v", erro)
	}
	defer cliente.Close()

	ctx := context.Background()

	// Verifica que é possível criar e consultar ConfiguracaoGlobal
	config, erro := cliente.ConfiguracaoGlobal.Create().
		SetModo("hibrido").
		Save(ctx)
	if erro != nil {
		t.Fatalf("erro ao criar ConfiguracaoGlobal: %v", erro)
	}
	if config.Modo != "hibrido" {
		t.Errorf("esperado modo 'hibrido', obtido '%s'", config.Modo)
	}
}

func TestNovoClienteCriaTabelasIntegracao(t *testing.T) {
	t.Setenv("DB_MODE", "local")
	t.Setenv("DB_DSN", "file::memory:?cache=shared&_fk=1")

	cliente, erro := infraestrutura.NovoCliente(context.Background())
	if erro != nil {
		t.Fatalf("erro ao criar cliente: %v", erro)
	}
	defer cliente.Close()

	ctx := context.Background()

	integracao, erro := cliente.Integracao.Create().
		SetChave("pagamentos").
		SetURLBase("https://api.pagamentos.com").
		Save(ctx)
	if erro != nil {
		t.Fatalf("erro ao criar Integracao: %v", erro)
	}
	if integracao.Chave != "pagamentos" {
		t.Errorf("esperado chave 'pagamentos', obtido '%s'", integracao.Chave)
	}
}

func TestNovoClienteCriaTabelasRegraMock(t *testing.T) {
	t.Setenv("DB_MODE", "local")
	t.Setenv("DB_DSN", "file::memory:?cache=shared&_fk=1")

	cliente, erro := infraestrutura.NovoCliente(context.Background())
	if erro != nil {
		t.Fatalf("erro ao criar cliente: %v", erro)
	}
	defer cliente.Close()

	ctx := context.Background()

	integracao, erro := cliente.Integracao.Create().
		SetChave("pedidos").
		SetURLBase("https://api.pedidos.com").
		Save(ctx)
	if erro != nil {
		t.Fatalf("erro ao criar Integracao: %v", erro)
	}

	resposta := []byte(`{"status":200,"headers":{},"body":{},"latencia_ms":0}`)
	regra, erro := cliente.RegraMock.Create().
		SetNome("retorna 200").
		SetResposta(resposta).
		SetIntegracao(integracao).
		Save(ctx)
	if erro != nil {
		t.Fatalf("erro ao criar RegraMock: %v", erro)
	}
	if regra.Nome != "retorna 200" {
		t.Errorf("esperado nome 'retorna 200', obtido '%s'", regra.Nome)
	}
	if !regra.Ativo {
		t.Error("esperado regra ativa por padrão")
	}
}
