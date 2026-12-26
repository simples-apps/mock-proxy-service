package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Integracao define o schema de uma integração cadastrada no serviço.
type Integracao struct {
	ent.Schema
}

func (Integracao) Fields() []ent.Field {
	return []ent.Field{
		field.String("chave").
			Unique().
			NotEmpty().
			Immutable(),
		field.String("url_base").
			NotEmpty(),
		field.Enum("modo").
			Values("real", "mock", "hibrido").
			Optional().
			Nillable(),
		// circuit_breaker: { limiar_falhas, janela_segundos, tempo_recuperacao_segundos }
		field.Bytes("circuit_breaker").
			Optional().
			Nillable(),
		// mock_padrao: { status, headers, body, latencia_ms }
		field.Bytes("mock_padrao").
			Optional().
			Nillable(),
		field.Time("criado_em").
			Default(time.Now).
			Immutable(),
		field.Time("atualizado_em").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (Integracao) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("regras_mock", RegraMock.Type),
	}
}
