// Pacote ui contém os templates Go Templ e as rotas
// da interface web do serviço.
package ui

import (
	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
)

// RegistrarRotas adiciona as rotas da UI no servidor Fiber fornecido.
func RegistrarRotas(app *fiber.App) {
	app.Get("/", func(c fiber.Ctx) error {
		return adaptor.HTTPHandler(templ.Handler(PaginaInicial()))(c)
	})
}
