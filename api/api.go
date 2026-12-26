// Pacote api contém a configuração do servidor HTTP (Go Fiber)
// e o registro de rotas.
package api

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

type servidorAPI struct {
	cliente    *ent.Client
	cb         *nucleo.GerenciadorCircuitBreaker
	httpClient *http.Client
}

// NovoServidor cria uma instância do servidor Fiber sem cliente de banco.
// Mantido para cenários leves (como health check e testes de UI sem persistência).
func NovoServidor() *fiber.App {
	return fiber.New()
}

// NovoServidorComCliente cria uma instância do servidor Fiber com as rotas
// da API de configuração e proxy registradas usando o cliente go-ent fornecido.
func NovoServidorComCliente(cliente *ent.Client) *fiber.App {
	servidor := fiber.New()
	RegistrarRotas(servidor, cliente)
	return servidor
}

// RegistrarRotas registra as rotas da API de configuração e do proxy no servidor Fiber.
func RegistrarRotas(servidor *fiber.App, cliente *ent.Client) {
	s := novoServidorAPI(cliente)
	s.registrarRotasConfiguracao(servidor)
	s.registrarRotasRegrasMock(servidor)
	s.registrarRotasProxy(servidor)
}

func novoServidorAPI(cliente *ent.Client) *servidorAPI {
	return &servidorAPI{
		cliente:    cliente,
		cb:         nucleo.NovoGerenciadorCircuitBreaker(),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// RegistrarRotaRaiz registra um handler de health check em GET /.
// Deve ser chamado quando a UI não está ativa.
func RegistrarRotaRaiz(servidor *fiber.App) {
	servidor.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
}
