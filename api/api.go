// Pacote api contém a configuração do servidor HTTP (Go Fiber)
// e o registro de rotas.
package api

import "github.com/gofiber/fiber/v3"

// NovoServidor cria uma instância do servidor Fiber.
// As rotas são registradas pelos pacotes que compõem o serviço
// (ex: ui.RegistrarRotas).
func NovoServidor() *fiber.App {
	return fiber.New()
}
