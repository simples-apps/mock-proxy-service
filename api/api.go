// Pacote api contém a configuração do servidor HTTP (Go Fiber)
// e o registro de rotas.
package api

import "github.com/gofiber/fiber/v3"

// NovoServidor cria e configura uma instância do servidor Fiber
// com as rotas do serviço registradas.
func NovoServidor() *fiber.App {
	app := fiber.New()
	configurarRotas(app)
	return app
}

func configurarRotas(app *fiber.App) {
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
}
