package api

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/configuracaoglobal"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/integracao"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/regramock"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

// ConfiguracaoGlobalDTO representa a configuração global na API.
type ConfiguracaoGlobalDTO struct {
	Modo         nucleo.Modo `json:"modo"`
	AtualizadoEm time.Time   `json:"atualizado_em,omitempty"`
}

// IntegracaoDTO representa uma Integração na API.
type IntegracaoDTO struct {
	ID             int                          `json:"id"`
	Chave          string                       `json:"chave"`
	URLBase        string                       `json:"url_base"`
	Modo           *nucleo.Modo                 `json:"modo,omitempty"`
	CircuitBreaker *nucleo.ConfigCircuitBreaker `json:"circuit_breaker,omitempty"`
	MockPadrao     *nucleo.RespostaMock         `json:"mock_padrao,omitempty"`
	CriadoEm       time.Time                    `json:"criado_em"`
	AtualizadoEm   time.Time                    `json:"atualizado_em"`
}

type integracaoEntrada struct {
	Chave          string                       `json:"chave"`
	URLBase        string                       `json:"url_base"`
	Modo           *nucleo.Modo                 `json:"modo"`
	CircuitBreaker *nucleo.ConfigCircuitBreaker `json:"circuit_breaker"`
	MockPadrao     *nucleo.RespostaMock         `json:"mock_padrao"`
}

func (s *servidorAPI) registrarRotasConfiguracao(app *fiber.App) {
	v1 := app.Group("/api/v1")

	v1.Get("/configuracao", s.obterConfiguracaoGlobal)
	v1.Put("/configuracao", s.atualizarConfiguracaoGlobal)

	v1.Get("/integracoes", s.listarIntegracoes)
	v1.Post("/integracoes", s.criarIntegracao)
	v1.Get("/integracoes/:id", s.obterIntegracao)
	v1.Put("/integracoes/:id", s.atualizarIntegracao)
	v1.Delete("/integracoes/:id", s.removerIntegracao)
}

func (s *servidorAPI) obterOuCriarConfigGlobal(ctx context.Context) (*ent.ConfiguracaoGlobal, error) {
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

func (s *servidorAPI) obterConfiguracaoGlobal(c fiber.Ctx) error {
	cfg, err := s.obterOuCriarConfigGlobal(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}
	return c.JSON(ConfiguracaoGlobalDTO{
		Modo:         nucleo.Modo(cfg.Modo),
		AtualizadoEm: cfg.AtualizadoEm,
	})
}

func (s *servidorAPI) atualizarConfiguracaoGlobal(c fiber.Ctx) error {
	var entrada struct {
		Modo nucleo.Modo `json:"modo"`
	}
	if err := c.Bind().JSON(&entrada); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "JSON inválido"})
	}
	if !nucleo.ValidarModo(entrada.Modo) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "modo deve ser real, mock ou hibrido"})
	}

	ctx := c.Context()
	cfg, err := s.obterOuCriarConfigGlobal(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	cfg, err = cfg.Update().
		SetModo(configuracaoglobal.Modo(entrada.Modo)).
		Save(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.JSON(ConfiguracaoGlobalDTO{
		Modo:         nucleo.Modo(cfg.Modo),
		AtualizadoEm: cfg.AtualizadoEm,
	})
}

func (s *servidorAPI) listarIntegracoes(c fiber.Ctx) error {
	itens, err := s.cliente.Integracao.Query().Order(ent.Asc(integracao.FieldID)).All(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}
	dtos := make([]IntegracaoDTO, 0, len(itens))
	for _, it := range itens {
		dtos = append(dtos, paraIntegracaoDTO(it))
	}
	return c.JSON(dtos)
}

func (s *servidorAPI) criarIntegracao(c fiber.Ctx) error {
	var entrada integracaoEntrada
	if err := c.Bind().JSON(&entrada); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "JSON inválido"})
	}
	entrada.Chave = strings.TrimSpace(entrada.Chave)
	entrada.URLBase = strings.TrimSpace(entrada.URLBase)
	if entrada.Chave == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo chave é obrigatório"})
	}
	if entrada.URLBase == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo url_base é obrigatório"})
	}
	if entrada.Modo != nil && *entrada.Modo != "" && !nucleo.ValidarModo(*entrada.Modo) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "modo deve ser real, mock ou hibrido"})
	}
	if err := nucleo.ValidarConfigCircuitBreaker(entrada.CircuitBreaker); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": err.Error()})
	}
	if err := nucleo.ValidarRespostaMock(entrada.MockPadrao); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": err.Error()})
	}

	create := s.cliente.Integracao.Create().
		SetChave(entrada.Chave).
		SetURLBase(entrada.URLBase)

	if entrada.Modo != nil && *entrada.Modo != "" {
		create.SetModo(integracao.Modo(*entrada.Modo))
	}
	if entrada.CircuitBreaker != nil {
		b, err := json.Marshal(entrada.CircuitBreaker)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "circuit_breaker inválido"})
		}
		create.SetCircuitBreaker(b)
	}
	if entrada.MockPadrao != nil {
		b, err := json.Marshal(entrada.MockPadrao)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "mock_padrao inválido"})
		}
		create.SetMockPadrao(b)
	}

	criada, err := create.Save(c.Context())
	if err != nil {
		if ent.IsConstraintError(err) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"erro": "chave de integração já cadastrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(paraIntegracaoDTO(criada))
}

func (s *servidorAPI) obterIntegracao(c fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	it, err := s.cliente.Integracao.Get(c.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "integração não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.JSON(paraIntegracaoDTO(it))
}

func (s *servidorAPI) atualizarIntegracao(c fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	var entrada integracaoEntrada
	if err := c.Bind().JSON(&entrada); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "JSON inválido"})
	}
	entrada.URLBase = strings.TrimSpace(entrada.URLBase)
	if entrada.URLBase == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "campo url_base é obrigatório"})
	}
	if entrada.Modo != nil && *entrada.Modo != "" && !nucleo.ValidarModo(*entrada.Modo) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "modo deve ser real, mock ou hibrido"})
	}
	if err := nucleo.ValidarConfigCircuitBreaker(entrada.CircuitBreaker); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": err.Error()})
	}
	if err := nucleo.ValidarRespostaMock(entrada.MockPadrao); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": err.Error()})
	}

	upd := s.cliente.Integracao.UpdateOneID(id).
		SetURLBase(entrada.URLBase)

	if entrada.Modo != nil && *entrada.Modo != "" {
		upd.SetModo(integracao.Modo(*entrada.Modo))
	} else {
		upd.ClearModo()
	}

	if entrada.CircuitBreaker != nil {
		b, err := json.Marshal(entrada.CircuitBreaker)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "circuit_breaker inválido"})
		}
		upd.SetCircuitBreaker(b)
	} else {
		upd.ClearCircuitBreaker()
	}

	if entrada.MockPadrao != nil {
		b, err := json.Marshal(entrada.MockPadrao)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "mock_padrao inválido"})
		}
		upd.SetMockPadrao(b)
	} else {
		upd.ClearMockPadrao()
	}

	atualizada, err := upd.Save(c.Context())
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "integração não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.JSON(paraIntegracaoDTO(atualizada))
}

func (s *servidorAPI) removerIntegracao(c fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"erro": "id inválido"})
	}

	ctx := c.Context()
	// Remove regras vinculadas antes de remover a integração (evita falha de FK).
	if _, err := s.cliente.RegraMock.Delete().Where(regramock.HasIntegracaoWith(integracao.ID(id))).Exec(ctx); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	if err := s.cliente.Integracao.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "integração não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func paraIntegracaoDTO(it *ent.Integracao) IntegracaoDTO {
	dto := IntegracaoDTO{
		ID:           it.ID,
		Chave:        it.Chave,
		URLBase:      it.URLBase,
		CriadoEm:     it.CriadoEm,
		AtualizadoEm: it.AtualizadoEm,
	}
	if it.Modo != nil {
		m := nucleo.Modo(*it.Modo)
		dto.Modo = &m
	}
	if it.CircuitBreaker != nil && len(*it.CircuitBreaker) > 0 {
		var cb nucleo.ConfigCircuitBreaker
		if json.Unmarshal(*it.CircuitBreaker, &cb) == nil {
			dto.CircuitBreaker = &cb
		}
	}
	if it.MockPadrao != nil && len(*it.MockPadrao) > 0 {
		var mp nucleo.RespostaMock
		if json.Unmarshal(*it.MockPadrao, &mp) == nil {
			dto.MockPadrao = &mp
		}
	}
	return dto
}

func parseIDParam(c fiber.Ctx, nome string) (int, error) {
	return strconv.Atoi(c.Params(nome))
}
