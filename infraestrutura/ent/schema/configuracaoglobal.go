package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// ConfiguracaoGlobal define o schema da configuração global do serviço.
// Tabela com uma única linha; o modo pode ser alterado em runtime.
type ConfiguracaoGlobal struct {
	ent.Schema
}

func (ConfiguracaoGlobal) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("modo").
			Values("real", "mock", "hibrido").
			Default("hibrido"),
		field.Time("atualizado_em").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

func (ConfiguracaoGlobal) Edges() []ent.Edge {
	return nil
}
