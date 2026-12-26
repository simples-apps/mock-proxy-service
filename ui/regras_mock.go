package ui

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/integracao"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/regramock"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

func (s *servidorUI) registrarRotasRegrasMock(app *fiber.App) {
	app.Get("/ui/integracoes/:id", s.paginaRegrasMock)
	app.Get("/ui/integracoes/:id/regras-mock/novo", s.formNovaRegraMock)
	app.Post("/ui/integracoes/:id/regras-mock", s.criarRegraMockUI)
	app.Get("/ui/integracoes/:id/regras-mock/:regra_id/editar", s.formEditarRegraMock)
	app.Put("/ui/integracoes/:id/regras-mock/:regra_id", s.atualizarRegraMockUI)
	app.Patch("/ui/integracoes/:id/regras-mock/:regra_id/ativar", s.alterarStatusRegraMockUI(true))
	app.Patch("/ui/integracoes/:id/regras-mock/:regra_id/desativar", s.alterarStatusRegraMockUI(false))
	app.Delete("/ui/integracoes/:id/regras-mock/:regra_id", s.removerRegraMockUI)
}

func (s *servidorUI) listarRegrasView(ctx context.Context, integracaoID int) ([]RegraMockView, error) {
	regras, err := s.cliente.RegraMock.Query().
		Where(regramock.HasIntegracaoWith(integracao.ID(integracaoID))).
		Order(ent.Asc(regramock.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]RegraMockView, 0, len(regras))
	for _, r := range regras {
		views = append(views, paraRegraMockView(r, integracaoID))
	}
	return views, nil
}

func paraRegraMockView(r *ent.RegraMock, integracaoID int) RegraMockView {
	v := RegraMockView{
		ID:           r.ID,
		IntegracaoID: integracaoID,
		Nome:         r.Nome,
		Ativo:        r.Ativo,
		RespStatus:   200,
	}
	if r.Criterios != nil && len(*r.Criterios) > 0 {
		var c nucleo.CriterioMatch
		if json.Unmarshal(*r.Criterios, &c) == nil {
			v.CriterioMetodo = c.Metodo
			v.CriterioPath = c.Path
			if len(c.Headers) > 0 {
				b, _ := json.Marshal(c.Headers)
				v.CriterioHeaders = string(b)
			}
			if len(c.Body) > 0 {
				b, _ := json.Marshal(c.Body)
				v.CriterioBody = string(b)
			}
		}
	}
	if len(r.Resposta) > 0 {
		var resp nucleo.RespostaMock
		if json.Unmarshal(r.Resposta, &resp) == nil {
			v.RespStatus = resp.Status
			v.RespBody = resp.Body
			v.RespLatenciaMs = resp.LatenciaMs
			if len(resp.Headers) > 0 {
				b, _ := json.Marshal(resp.Headers)
				v.RespHeaders = string(b)
			}
		}
	}
	return v
}

func (s *servidorUI) paginaRegrasMock(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	ctx := c.Context()
	it, err := s.cliente.Integracao.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).SendString("integração não encontrada")
		}
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	regras, err := s.listarRegrasView(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, PaginaRegrasMock(paraIntegracaoView(it), regras))
}

func (s *servidorUI) formNovaRegraMock(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	return render(c, FormularioRegraMock(RegraMockView{IntegracaoID: id, Ativo: true, RespStatus: 200}, false, ""))
}

func (s *servidorUI) formEditarRegraMock(c fiber.Ctx) error {
	id, regraID, err := parseIDsRegraUI(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	r, err := s.cliente.RegraMock.Query().
		Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
		First(c.Context())
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).SendString("regra mock não encontrada")
		}
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, FormularioRegraMock(paraRegraMockView(r, id), true, ""))
}

func (s *servidorUI) criarRegraMockUI(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	nome := strings.TrimSpace(c.FormValue("nome"))
	if nome == "" {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioRegraMock(RegraMockView{IntegracaoID: id, Ativo: true, RespStatus: 200}, false, "Nome é obrigatório."))
	}

	ctx := c.Context()
	it, err := s.cliente.Integracao.Get(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("integração não encontrada")
	}

	criterios, err := lerCriteriosForm(c)
	if err != nil {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioRegraMock(RegraMockView{IntegracaoID: id, Nome: nome, Ativo: c.FormValue("ativo") == "on", RespStatus: 200}, false, err.Error()))
	}
	resposta, err := lerRespostaForm(c)
	if err != nil {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioRegraMock(RegraMockView{IntegracaoID: id, Nome: nome, Ativo: c.FormValue("ativo") == "on", RespStatus: 200}, false, err.Error()))
	}
	respBytes, _ := json.Marshal(resposta)

	create := s.cliente.RegraMock.Create().
		SetNome(nome).
		SetAtivo(c.FormValue("ativo") == "on").
		SetResposta(respBytes).
		SetIntegracao(it)

	if criterios != nil {
		critBytes, _ := json.Marshal(criterios)
		create.SetCriterios(critBytes)
	}

	if _, err := create.Save(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	regras, err := s.listarRegrasView(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("HX-Trigger", "fecharModal")
	return render(c, ListaRegrasMock(id, regras))
}

func (s *servidorUI) atualizarRegraMockUI(c fiber.Ctx) error {
	id, regraID, err := parseIDsRegraUI(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	nome := strings.TrimSpace(c.FormValue("nome"))
	if nome == "" {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioRegraMock(RegraMockView{ID: regraID, IntegracaoID: id, Ativo: c.FormValue("ativo") == "on", RespStatus: 200}, true, "Nome é obrigatório."))
	}

	ctx := c.Context()
	r, err := s.cliente.RegraMock.Query().
		Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
		First(ctx)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("regra mock não encontrada")
	}

	criterios, err := lerCriteriosForm(c)
	if err != nil {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioRegraMock(RegraMockView{ID: regraID, IntegracaoID: id, Nome: nome, Ativo: c.FormValue("ativo") == "on", RespStatus: 200}, true, err.Error()))
	}
	resposta, err := lerRespostaForm(c)
	if err != nil {
		c.Set("HX-Retarget", "#modal-form-body")
		c.Set("HX-Reswap", "innerHTML")
		return render(c, FormularioRegraMock(RegraMockView{ID: regraID, IntegracaoID: id, Nome: nome, Ativo: c.FormValue("ativo") == "on", RespStatus: 200}, true, err.Error()))
	}
	respBytes, _ := json.Marshal(resposta)

	upd := r.Update().
		SetNome(nome).
		SetAtivo(c.FormValue("ativo") == "on").
		SetResposta(respBytes)

	if criterios != nil {
		critBytes, _ := json.Marshal(criterios)
		upd.SetCriterios(critBytes)
	} else {
		upd.ClearCriterios()
	}

	if _, err := upd.Save(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	regras, err := s.listarRegrasView(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("HX-Trigger", "fecharModal")
	return render(c, ListaRegrasMock(id, regras))
}

func (s *servidorUI) alterarStatusRegraMockUI(ativo bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, regraID, err := parseIDsRegraUI(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("id inválido")
		}
		ctx := c.Context()
		r, err := s.cliente.RegraMock.Query().
			Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
			First(ctx)
		if err != nil {
			return c.Status(fiber.StatusNotFound).SendString("regra mock não encontrada")
		}
		if _, err := r.Update().SetAtivo(ativo).Save(ctx); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		regras, err := s.listarRegrasView(ctx, id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		return render(c, ListaRegrasMock(id, regras))
	}
}

func (s *servidorUI) removerRegraMockUI(c fiber.Ctx) error {
	id, regraID, err := parseIDsRegraUI(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("id inválido")
	}
	ctx := c.Context()
	r, err := s.cliente.RegraMock.Query().
		Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
		First(ctx)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("regra mock não encontrada")
	}
	if err := s.cliente.RegraMock.DeleteOneID(r.ID).Exec(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	regras, err := s.listarRegrasView(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return render(c, ListaRegrasMock(id, regras))
}

func parseIDsRegraUI(c fiber.Ctx) (int, int, error) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return 0, 0, err
	}
	regraID, err := strconv.Atoi(c.Params("regra_id"))
	if err != nil {
		return 0, 0, err
	}
	return id, regraID, nil
}

func lerCriteriosForm(c fiber.Ctx) (*nucleo.CriterioMatch, error) {
	metodo := strings.TrimSpace(c.FormValue("criterio_metodo"))
	path := strings.TrimSpace(c.FormValue("criterio_path"))
	headersStr := strings.TrimSpace(c.FormValue("criterio_headers"))
	bodyStr := strings.TrimSpace(c.FormValue("criterio_body"))

	var headers map[string]string
	if headersStr != "" {
		if err := json.Unmarshal([]byte(headersStr), &headers); err != nil {
			return nil, errForm("JSON inválido em headers dos critérios.")
		}
	}
	var body map[string]any
	if bodyStr != "" {
		if err := json.Unmarshal([]byte(bodyStr), &body); err != nil {
			return nil, errForm("JSON inválido em body JSONPath dos critérios.")
		}
	}

	if metodo == "" && path == "" && len(headers) == 0 && len(body) == 0 {
		return nil, nil
	}
	return &nucleo.CriterioMatch{
		Metodo:  metodo,
		Path:    path,
		Headers: headers,
		Body:    body,
	}, nil
}

func lerRespostaForm(c fiber.Ctx) (nucleo.RespostaMock, error) {
	status, _ := strconv.Atoi(c.FormValue("resp_status"))
	if status <= 0 {
		status = 200
	}
	latencia, _ := strconv.Atoi(c.FormValue("resp_latencia_ms"))
	headersStr := strings.TrimSpace(c.FormValue("resp_headers"))
	var headers map[string]string
	if headersStr != "" {
		if err := json.Unmarshal([]byte(headersStr), &headers); err != nil {
			return nucleo.RespostaMock{}, errForm("JSON inválido em headers da resposta.")
		}
	}
	resp := nucleo.RespostaMock{
		Status:     status,
		Headers:    headers,
		Body:       c.FormValue("resp_body"),
		LatenciaMs: latencia,
	}
	if err := nucleo.ValidarRespostaMock(&resp); err != nil {
		return nucleo.RespostaMock{}, err
	}
	return resp, nil
}

type errForm string

func (e errForm) Error() string { return string(e) }
