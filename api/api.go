// Pacote api contém a configuração do servidor HTTP (Go Fiber)
// e o registro de rotas.
package api

import "github.com/gofiber/fiber/v3"

// NovoServidor cria uma instância do servidor Fiber com as rotas da API registradas.
func NovoServidor() *fiber.App {
	servidor := fiber.New()
	configurarRotas(servidor)
	return servidor
}

// RegistrarRotaRaiz registra um handler de health check em GET /.
// Deve ser chamado quando a UI não está ativa.
func RegistrarRotaRaiz(servidor *fiber.App) {
	servidor.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
}

func configurarRotas(servidor *fiber.App) {
	// Rotas específicas da API serão adicionadas aqui.
}
