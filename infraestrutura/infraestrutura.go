// Pacote infraestrutura contém o código de persistência (go-ent)
// e clientes para integrações externas.
package infraestrutura

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// NovoCliente cria um cliente go-ent de acordo com DB_MODE e DB_DSN.
// DB_MODE aceita "local" (SQLite) ou "shared" (PostgreSQL).
// DB_DSN é a string de conexão do banco.
func NovoCliente(ctx context.Context) (*ent.Client, error) {
	modo := os.Getenv("DB_MODE")
	dsn := os.Getenv("DB_DSN")

	var cliente *ent.Client

	switch modo {
	case "shared":
		if dsn == "" {
			return nil, fmt.Errorf("infraestrutura: DB_DSN obrigatório para DB_MODE=shared")
		}
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			return nil, fmt.Errorf("infraestrutura: erro ao abrir PostgreSQL: %w", err)
		}
		drv := entsql.OpenDB(dialect.Postgres, db)
		cliente = ent.NewClient(ent.Driver(drv))
	default: // "local" ou vazio
		if dsn == "" {
			dsn = "file:mock-proxy.db?cache=shared&_fk=1"
		}
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, fmt.Errorf("infraestrutura: erro ao abrir SQLite: %w", err)
		}
		drv := entsql.OpenDB(dialect.SQLite, db)
		cliente = ent.NewClient(ent.Driver(drv))
	}

	if err := cliente.Schema.Create(ctx); err != nil {
		return nil, fmt.Errorf("infraestrutura: erro ao executar migração: %w", err)
	}

	return cliente, nil
}
