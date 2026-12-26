// Pacote ui contém os templates Go Templ e as rotas
// da interface web do serviço.
package ui

import (
	"context"
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/configuracaoglobal"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/integracao"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/regramock"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

//go:embed static/logo.jpg
var logoSimplesApps []byte

type servidorUI struct {
	cliente *ent.Client
}

func registrarLogo(app *fiber.App) {
	app.Get("/ui/static/logo.jpg", func(c fiber.Ctx) error {
		c.Set("Content-Type", "image/jpeg")
		c.Set("Cache-Control", "public, max-age=86400")
		return c.Send(logoSimplesApps)
	})
}

// RegistrarRotas adiciona a rota básica da UI sem persistência.
func RegistrarRotas(app *fiber.App) {
	registrarLogo(app)
	app.Get("/", func(c fiber.Ctx) error {
		return render(c, PaginaInicial())
	})
}

// RegistrarRotasComCliente adiciona todas as rotas da UI (Go Templ + HTMX)
// conectadas ao cliente go-ent fornecido.
func RegistrarRotasComCliente(app *fiber.App, cliente *ent.Client) {
	registrarLogo(app)
	s := &servidorUI{cliente: cliente}

	app.Get("/", s.paginaDashboard)
	app.Put("/ui/configuracao", s.atualizarConfigGlobal)

	app.Get("/ui/integracoes/novo", s.formNovaIntegracao)
	app.Post("/ui/integracoes", s.criarIntegracao)
	app.Get("/ui/integracoes/:id/editar", s.formEditarIntegracao)
	app.Put("/ui/integracoes/:id", s.atualizarIntegracao)
	app.Delete("/ui/integracoes/:id", s.removerIntegracao)

	s.registrarRotasRegrasMock(app)
}

func render(c fiber.Ctx, comp templ.Component) error {
	return adaptor.HTTPHandler(templ.Handler(comp))(c)
}

func (s *servidorUI) obterOuCriarConfigGlobal(ctx context.Context) (*ent.ConfiguracaoGlobal, error) {
	cfg, err := s.cliente.ConfiguracaoGlobal.Query().First(ctx)
	if err == nil {
		return cfg, nil
	}
	if !ent.IsNotFound(err) {
		return nil, err
	}
	return s.cliente.ConfiguracaoGlobal.Create().
		SetModo(configuracaoglobal.ModoHibrido).
		Save(ctx)
}

func (s *servidorUI) listarIntegracoesView(ctx context.Context) ([]IntegracaoView, error) {
	itens, err := s.cliente.Integracao.Query().Order(ent.Asc(integracao.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]IntegracaoView, 0, len(itens))
	for _, it := range itens {
		views = append(views, paraIntegracaoView(it))
	}
	return views, nil
}

func paraIntegracaoView(it *ent.Integracao) IntegracaoView {
	v := IntegracaoView{
		ID:         it.ID,
		Chave:      it.Chave,
		URLBase:    it.URLBase,
		MockStatus: 503,
	}
	if it.Modo != nil {
		v.Modo = string(*it.Modo)
	}
	if it.CircuitBreaker != nil && len(*it.CircuitBreaker) > 0 {
		var cb nucleo.ConfigCircuitBreaker
		if json.Unmarshal(*it.CircuitBreaker, &cb) == nil {
			v.LimiarFalhas = cb.LimiarFalhas
			v.JanelaSegundos = cb.JanelaSegundos
			v.TempoRecSegs = cb.TempoRecuperacaoSegundos
		}
	}
	if it.MockPadrao != nil && len(*it.MockPadrao) > 0 {
		var mp nucleo.RespostaMock
		if json.Unmarshal(*it.MockPadrao, &mp) == nil {
			v.TemMockPadrao = true
			v.MockStatus = mp.Status
			v.MockBody = mp.Body
			v.MockLatenciaMs = mp.LatenciaMs
		}
	}
	return v
}

func (s *servidorUI) paginaDashboard(c fiber.Ctx) error {
	ctx := c.Context()
	cfg, err := s.obterOuCriarConfigGlobal(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	itens, err := s.listarIntegracoesView(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, PaginaDashboard(nucleo.Modo(cfg.Modo), itens))
}

func (s *servidorUI) atualizarConfigGlobal(c fiber.Ctx) error {
	modo := nucleo.Modo(strings.TrimSpace(c.FormValue("modo")))
	if !nucleo.ValidarModo(modo) {
		return c.Status(fiber.StatusBadRequest).SendString("modo inválido")
	}

	ctx := c.Context()
	cfg, err := s.obterOuCriarConfigGlobal(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	cfg, err = cfg.Update().SetModo(configuracaoglobal.Modo(modo)).Save(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, SecaoConfiguracaoGlobal(nucleo.Modo(cfg.Modo), "Salvo!"))
}

func (s *servidorUI) formNovaIntegracao(c fiber.Ctx) error {
	return render(c, FormularioIntegracao(IntegracaoView{MockStatus: 503}, false, ""))
}

func (s *servidorUI) formEditarIntegracao(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	it, err := s.cliente.Integracao.Get(c.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).SendString("integração não encontrada")
		}
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, FormularioIntegracao(paraIntegracaoView(it), true, ""))
}

func (s *servidorUI) criarIntegracao(c fiber.Ctx) error {
	chave := strings.TrimSpace(c.FormValue("chave"))
	urlBase := strings.TrimSpace(c.FormValue("url_base"))
	modoStr := strings.TrimSpace(c.FormValue("modo"))

	if chave == "" || urlBase == "" {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioIntegracao(IntegracaoView{Chave: chave, URLBase: urlBase, Modo: modoStr, MockStatus: 503}, false, "Chave e URL Base são obrigatórios."))
	}

	create := s.cliente.Integracao.Create().
		SetChave(chave).
		SetURLBase(urlBase)

	if modoStr != "" && nucleo.ValidarModo(nucleo.Modo(modoStr)) {
		create.SetModo(integracao.Modo(modoStr))
	}
	if cb := lerCircuitBreakerForm(c); cb != nil {
		b, _ := json.Marshal(cb)
		create.SetCircuitBreaker(b)
	}
	if mp := lerMockPadraoForm(c); mp != nil {
		b, _ := json.Marshal(mp)
		create.SetMockPadrao(b)
	}

	ctx := c.Context()
	if _, err := create.Save(ctx); err != nil {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioIntegracao(IntegracaoView{Chave: chave, URLBase: urlBase, Modo: modoStr, MockStatus: 503}, false, "Erro ao cadastrar integração (verifique se a chave já existe)."))
	}

	itens, err := s.listarIntegracoesView(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("HX-Trigger", "fecharModal")
	return render(c, ListaIntegracoes(itens))
}

func (s *servidorUI) atualizarIntegracao(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}

	urlBase := strings.TrimSpace(c.FormValue("url_base"))
	modoStr := strings.TrimSpace(c.FormValue("modo"))
	if urlBase == "" {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioIntegracao(IntegracaoView{ID: id, URLBase: urlBase, Modo: modoStr, MockStatus: 503}, true, "URL Base é obrigatória."))
	}

	upd := s.cliente.Integracao.UpdateOneID(id).SetURLBase(urlBase)
	if modoStr != "" && nucleo.ValidarModo(nucleo.Modo(modoStr)) {
		upd.SetModo(integracao.Modo(modoStr))
	} else {
		upd.ClearModo()
	}
	if cb := lerCircuitBreakerForm(c); cb != nil {
		b, _ := json.Marshal(cb)
		upd.SetCircuitBreaker(b)
	} else {
		upd.ClearCircuitBreaker()
	}
	if mp := lerMockPadraoForm(c); mp != nil {
		b, _ := json.Marshal(mp)
		upd.SetMockPadrao(b)
	} else {
		upd.ClearMockPadrao()
	}

	ctx := c.Context()
	if _, err := upd.Save(ctx); err != nil {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioIntegracao(IntegracaoView{ID: id, URLBase: urlBase, Modo: modoStr, MockStatus: 503}, true, "Erro ao atualizar integração."))
	}

	itens, err := s.listarIntegracoesView(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("HX-Trigger", "fecharModal")
	return render(c, ListaIntegracoes(itens))
}

func (s *servidorUI) removerIntegracao(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}

	ctx := c.Context()
	if _, err := s.cliente.RegraMock.Delete().Where(regramock.HasIntegracaoWith(integracao.ID(id))).Exec(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	if err := s.cliente.Integracao.DeleteOneID(id).Exec(ctx); err != nil && !ent.IsNotFound(err) {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	itens, err := s.listarIntegracoesView(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, ListaIntegracoes(itens))
}

func lerCircuitBreakerForm(c fiber.Ctx) *nucleo.ConfigCircuitBreaker {
	limiar, _ := strconv.Atoi(c.FormValue("limiar_falhas"))
	janela, _ := strconv.Atoi(c.FormValue("janela_segundos"))
	rec, _ := strconv.Atoi(c.FormValue("tempo_recuperacao_segundos"))
	if limiar <= 0 {
		return nil
	}
	return &nucleo.ConfigCircuitBreaker{
		LimiarFalhas:             limiar,
		JanelaSegundos:           janela,
		TempoRecuperacaoSegundos: rec,
	}
}

func lerMockPadraoForm(c fiber.Ctx) *nucleo.RespostaMock {
	if c.FormValue("tem_mock_padrao") != "on" {
		return nil
	}
	status, _ := strconv.Atoi(c.FormValue("mock_status"))
	if status <= 0 {
		status = 503
	}
	latencia, _ := strconv.Atoi(c.FormValue("mock_latencia_ms"))
	return &nucleo.RespostaMock{
		Status:     status,
		Body:       c.FormValue("mock_body"),
		LatenciaMs: latencia,
	}
}
