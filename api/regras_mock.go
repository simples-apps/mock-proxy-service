package api

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/integracao"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/regramock"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

// RegraMockDTO representa uma Regra Mock na API.
type RegraMockDTO struct {
	ID           int                   `json:"id"`
	IntegracaoID int                   `json:"integracao_id"`
	Nome         string                `json:"nome"`
	Ativo        bool                  `json:"ativo"`
	Criterios    *nucleo.CriterioMatch `json:"criterios,omitempty"`
	Resposta     nucleo.RespostaMock   `json:"resposta"`
	CriadoEm     time.Time             `json:"criado_em"`
	AtualizadoEm time.Time             `json:"atualizado_em"`
}

type regraMockEntrada struct {
	Nome      string                `json:"nome"`
	Ativo     *bool                 `json:"ativo"`
	Criterios *nucleo.CriterioMatch `json:"criterios"`
	Resposta  *nucleo.RespostaMock  `json:"resposta"`
}

func (s *servidorAPI) registrarRotasRegrasMock(app *fiber.App) {
	grupo := app.Group("/api/v1/integracoes/:id/regras-mock")
	grupo.Get("/", s.listarRegrasMock)
	grupo.Post("/", s.criarRegraMock)
	grupo.Get("/:regra_id", s.obterRegraMock)
	grupo.Put("/:regra_id", s.atualizarRegraMock)
	grupo.Delete("/:regra_id", s.removerRegraMock)
	grupo.Patch("/:regra_id/ativar", s.alterarStatusRegraMock(true))
	grupo.Patch("/:regra_id/desativar", s.alterarStatusRegraMock(false))
}

func (s *servidorAPI) listarRegrasMock(c fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	ctx := c.Context()
	existe, err := s.cliente.Integracao.Query().Where(integracao.ID(id)).Exist(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}
	if !existe {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "integração não encontrada"})
	}

	regras, err := s.cliente.RegraMock.Query().
		Where(regramock.HasIntegracaoWith(integracao.ID(id))).
		Order(ent.Asc(regramock.FieldID)).
		All(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	dtos := make([]RegraMockDTO, 0, len(regras))
	for _, r := range regras {
		dtos = append(dtos, paraRegraMockDTO(r, id))
	}
	return c.JSON(dtos)
}

func (s *servidorAPI) criarRegraMock(c fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	var entrada regraMockEntrada
	if err := c.Bind().JSON(&entrada); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "JSON inválido"})
	}
	entrada.Nome = strings.TrimSpace(entrada.Nome)
	if entrada.Nome == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo nome é obrigatório"})
	}
	if entrada.Resposta == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo resposta é obrigatório"})
	}
	if err := nucleo.ValidarRespostaMock(entrada.Resposta); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": err.Error()})
	}

	ctx := c.Context()
	it, err := s.cliente.Integracao.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "integração não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	respBytes, err := json.Marshal(entrada.Resposta)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "resposta inválida"})
	}

	create := s.cliente.RegraMock.Create().
		SetNome(entrada.Nome).
		SetResposta(respBytes).
		SetIntegracao(it)

	if entrada.Ativo != nil {
		create.SetAtivo(*entrada.Ativo)
	}
	if entrada.Criterios != nil {
		critBytes, err := json.Marshal(entrada.Criterios)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "criterios inválidos"})
		}
		create.SetCriterios(critBytes)
	}

	criada, err := create.Save(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(paraRegraMockDTO(criada, id))
}

func (s *servidorAPI) obterRegraMock(c fiber.Ctx) error {
	id, regraID, err := parseIDsRegra(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	r, err := s.cliente.RegraMock.Query().
		Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
		First(c.Context())
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "regra mock não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.JSON(paraRegraMockDTO(r, id))
}

func (s *servidorAPI) atualizarRegraMock(c fiber.Ctx) error {
	id, regraID, err := parseIDsRegra(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	var entrada regraMockEntrada
	if err := c.Bind().JSON(&entrada); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "JSON inválido"})
	}
	entrada.Nome = strings.TrimSpace(entrada.Nome)
	if entrada.Nome == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo nome é obrigatório"})
	}
	if entrada.Resposta == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo resposta é obrigatório"})
	}
	if err := nucleo.ValidarRespostaMock(entrada.Resposta); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": err.Error()})
	}

	ctx := c.Context()
	r, err := s.cliente.RegraMock.Query().
		Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "regra mock não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	respBytes, err := json.Marshal(entrada.Resposta)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "resposta inválida"})
	}

	upd := r.Update().
		SetNome(entrada.Nome).
		SetResposta(respBytes)

	if entrada.Ativo != nil {
		upd.SetAtivo(*entrada.Ativo)
	}
	if entrada.Criterios != nil {
		critBytes, err := json.Marshal(entrada.Criterios)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "criterios inválidos"})
		}
		upd.SetCriterios(critBytes)
	} else {
		upd.ClearCriterios()
	}

	atualizada, err := upd.Save(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.JSON(paraRegraMockDTO(atualizada, id))
}

func (s *servidorAPI) removerRegraMock(c fiber.Ctx) error {
	id, regraID, err := parseIDsRegra(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	ctx := c.Context()
	r, err := s.cliente.RegraMock.Query().
		Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "regra mock não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	if err := s.cliente.RegraMock.DeleteOneID(r.ID).Exec(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (s *servidorAPI) alterarStatusRegraMock(ativo bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, regraID, err := parseIDsRegra(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
		}

		ctx := c.Context()
		r, err := s.cliente.RegraMock.Query().
			Where(regramock.ID(regraID), regramock.HasIntegracaoWith(integracao.ID(id))).
			First(ctx)
		if err != nil {
			if ent.IsNotFound(err) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "regra mock não encontrada"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
		}

		atualizada, err := r.Update().SetAtivo(ativo).Save(ctx)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
		}

		return c.JSON(paraRegraMockDTO(atualizada, id))
	}
}

func parseIDsRegra(c fiber.Ctx) (int, int, error) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return 0, 0, err
	}
	regraID, err := parseIDParam(c, "regra_id")
	if err != nil {
		return 0, 0, err
	}
	return id, regraID, nil
}

func paraRegraMockDTO(r *ent.RegraMock, integracaoID int) RegraMockDTO {
	dto := RegraMockDTO{
		ID:           r.ID,
		IntegracaoID: integracaoID,
		Nome:         r.Nome,
		Ativo:        r.Ativo,
		CriadoEm:     r.CriadoEm,
		AtualizadoEm: r.AtualizadoEm,
	}
	if r.Criterios != nil && len(*r.Criterios) > 0 {
		var c nucleo.CriterioMatch
		if json.Unmarshal(*r.Criterios, &c) == nil {
			dto.Criterios = &c
		}
	}
	if len(r.Resposta) > 0 {
		_ = json.Unmarshal(r.Resposta, &dto.Resposta)
	}
	return dto
}
