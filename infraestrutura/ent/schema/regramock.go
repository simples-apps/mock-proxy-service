package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// RegraMock define o schema de uma regra de mock vinculada a uma Integracao.
type RegraMock struct {
	ent.Schema
}

func (RegraMock) Fields() []ent.Field {
	return []ent.Field{
		field.String("nome").
			NotEmpty(),
		field.Bool("ativo").
			Default(true),
		// criterios: { metodo, path, headers, body }
		field.Bytes("criterios").
			Optional().
			Nillable(),
		// resposta: { status, headers, body, latencia_ms }
		field.Bytes("resposta").
			NotEmpty(),
		field.Time("criado_em").
			Default(time.Now).
			Immutable(),
		field.Time("atualizado_em").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (RegraMock) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("integracao", Integracao.Type).
			Ref("regras_mock").
			Unique().
			Required(),
	}
}
