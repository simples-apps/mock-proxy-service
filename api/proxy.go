package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/integracao"
	"github.com/simples-apps/mock-proxy-service/infraestrutura/ent/regramock"
	"github.com/simples-apps/mock-proxy-service/nucleo"
)

var hopByHopHeaders = map[string]bool{
	"connection":          true,
	"keep-alive":          true,
	"proxy-authenticate":  true,
	"proxy-authorization": true,
	"te":                  true,
	"trailers":            true,
	"transfer-encoding":   true,
	"upgrade":             true,
	"host":                true,
	"content-length":      true,
}

func (s *servidorAPI) registrarRotasProxy(app *fiber.App) {
	app.All("/:chave/*", s.encaminharProxy)
	app.All("/:chave", s.encaminharProxy)
}

func (s *servidorAPI) encaminharProxy(c fiber.Ctx) error {
	chave := c.Params("chave")
	if chave == "" || chave == "api" || chave == "ui" {
		return c.Next()
	}

	ctx := c.Context()
	it, err := s.cliente.Integracao.Query().
		Where(integracao.ChaveEQ(chave)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "integração não encontrada"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	cfgGlobal, err := s.obterOuCriarConfigGlobal(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	var modoIntegracao *nucleo.Modo
	if it.Modo != nil {
		m := nucleo.Modo(*it.Modo)
		modoIntegracao = &m
	}
	modoEfetivo := nucleo.ResolverModo(nucleo.Modo(cfgGlobal.Modo), modoIntegracao)

	entRegras, err := s.cliente.RegraMock.Query().
		Where(regramock.HasIntegracaoWith(integracao.ID(it.ID))).
		Order(ent.Asc(regramock.FieldID)).
		All(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"erro": err.Error()})
	}

	regras := make([]nucleo.RegraMock, 0, len(entRegras))
	for _, er := range entRegras {
		regras = append(regras, paraRegraNucleo(er))
	}

	endpoint := c.Params("*")
	if !strings.HasPrefix(endpoint, "/") {
		endpoint = "/" + endpoint
	}

	headersReq := make(map[string]string)
	for k, v := range c.Request().Header.All() {
		headersReq[string(k)] = string(v)
	}

	bodyReq := c.Body()
	reqNucleo := nucleo.Requisicao{
		Metodo:  c.Method(),
		Path:    endpoint,
		Headers: headersReq,
		Body:    bodyReq,
	}

	var mockPadrao *nucleo.RespostaMock
	if it.MockPadrao != nil && len(*it.MockPadrao) > 0 {
		var mp nucleo.RespostaMock
		if json.Unmarshal(*it.MockPadrao, &mp) == nil {
			mockPadrao = &mp
		}
	}

	var cb *nucleo.CircuitBreaker
	if it.CircuitBreaker != nil && len(*it.CircuitBreaker) > 0 {
		var cfgCB nucleo.ConfigCircuitBreaker
		if json.Unmarshal(*it.CircuitBreaker, &cfgCB) == nil {
			cb = s.cb.Obter(it.Chave, cfgCB)
		}
	}

	decisao := nucleo.DecidirAcao(modoEfetivo, regras, reqNucleo, cb, mockPadrao, time.Now())

	switch decisao.Tipo {
	case nucleo.AcaoMock:
		return responderMock(c, decisao.Resposta)

	case nucleo.AcaoNaoEncontrado:
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"erro": "nenhuma regra mock satisfez a requisição"})

	default: // nucleo.AcaoReal
		var cbAtivo *nucleo.CircuitBreaker
		if modoEfetivo == nucleo.ModoHibrido && mockPadrao != nil {
			cbAtivo = cb
		}
		return s.encaminharParaReal(c, it.URLBase, endpoint, bodyReq, cbAtivo)
	}
}

func responderMock(c fiber.Ctx, resp nucleo.RespostaMock) error {
	if resp.LatenciaMs > 0 {
		time.Sleep(time.Duration(resp.LatenciaMs) * time.Millisecond)
	}
	for k, v := range resp.Headers {
		c.Set(k, v)
	}
	status := resp.Status
	if status == 0 {
		status = http.StatusOK
	}
	return c.Status(status).SendString(resp.Body)
}

func (s *servidorAPI) encaminharParaReal(
	c fiber.Ctx,
	urlBase string,
	endpoint string,
	bodyReq []byte,
	cb *nucleo.CircuitBreaker,
) error {
	destino := strings.TrimRight(urlBase, "/") + "/" + strings.TrimLeft(endpoint, "/")
	if qs := string(c.Request().URI().QueryString()); qs != "" {
		destino += "?" + qs
	}

	req, err := http.NewRequestWithContext(c.Context(), c.Method(), destino, bytes.NewReader(bodyReq))
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"erro": "erro ao criar requisição para integração real"})
	}

	for k, v := range c.Request().Header.All() {
		chave := string(k)
		if hopByHopHeaders[strings.ToLower(chave)] {
			continue
		}
		req.Header.Set(chave, string(v))
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		if cb != nil {
			cb.RegistrarFalha(time.Now())
		}
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"erro": "erro ao encaminhar para integração real"})
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		if cb != nil {
			cb.RegistrarFalha(time.Now())
		}
	} else {
		if cb != nil {
			cb.RegistrarSucesso()
		}
	}

	for k, vals := range resp.Header {
		if hopByHopHeaders[strings.ToLower(k)] {
			continue
		}
		for _, v := range vals {
			c.Append(k, v)
		}
	}

	corpoResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"erro": "erro ao ler resposta da integração real"})
	}

	return c.Status(resp.StatusCode).Send(corpoResp)
}

func paraRegraNucleo(er *ent.RegraMock) nucleo.RegraMock {
	r := nucleo.RegraMock{
		ID:    er.ID,
		Nome:  er.Nome,
		Ativo: er.Ativo,
	}
	if er.Criterios != nil && len(*er.Criterios) > 0 {
		var c nucleo.CriterioMatch
		if json.Unmarshal(*er.Criterios, &c) == nil {
			r.Criterios = &c
		}
	}
	if len(er.Resposta) > 0 {
		_ = json.Unmarshal(er.Resposta, &r.Resposta)
	}
	return r
}
