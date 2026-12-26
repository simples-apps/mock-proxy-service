// Pacote nucleo contém a lógica de domínio do serviço:
// resolução de Modo, avaliação de Regras Mock, Integration Mock e Circuit Breaker.
package nucleo

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Modo define como as requisições de uma Integração são tratadas.
type Modo string

const (
	ModoReal    Modo = "real"
	ModoMock    Modo = "mock"
	ModoHibrido Modo = "hibrido"
)

// ValidarModo informa se o modo informado é um dos valores aceitos.
func ValidarModo(m Modo) bool {
	switch m {
	case ModoReal, ModoMock, ModoHibrido:
		return true
	default:
		return false
	}
}

// ResolverModo retorna o modo efetivo de uma Integração.
// Quando modoIntegracao é não nulo e válido, sobrescreve modoGlobal.
func ResolverModo(modoGlobal Modo, modoIntegracao *Modo) Modo {
	if modoIntegracao != nil && ValidarModo(*modoIntegracao) {
		return *modoIntegracao
	}
	return modoGlobal
}

// ValidarConfigCircuitBreaker valida os parâmetros do Circuit Breaker.
func ValidarConfigCircuitBreaker(cfg *ConfigCircuitBreaker) error {
	if cfg == nil {
		return nil
	}
	if cfg.LimiarFalhas < 0 {
		return erroValidacao("limiar_falhas não pode ser negativo")
	}
	if cfg.JanelaSegundos < 0 {
		return erroValidacao("janela_segundos não pode ser negativo")
	}
	if cfg.TempoRecuperacaoSegundos < 0 {
		return erroValidacao("tempo_recuperacao_segundos não pode ser negativo")
	}
	return nil
}

// ValidarRespostaMock valida uma Resposta Mock (status e latência).
func ValidarRespostaMock(r *RespostaMock) error {
	if r == nil {
		return nil
	}
	if r.Status != 0 && (r.Status < 100 || r.Status > 599) {
		return erroValidacao("status HTTP deve estar entre 100 e 599")
	}
	if r.LatenciaMs < 0 {
		return erroValidacao("latencia_ms não pode ser negativo")
	}
	return nil
}

type erroValidacao string

func (e erroValidacao) Error() string { return string(e) }

// RespostaMock representa a resposta fictícia retornada por uma Regra Mock
// ou pelo Mock Padrão de uma Integração.
type RespostaMock struct {
	Status     int               `json:"status"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       string            `json:"body,omitempty"`
	LatenciaMs int               `json:"latencia_ms,omitempty"`
}

// CriterioMatch define as condições que uma requisição deve satisfazer
// para acionar uma Regra Mock. Critérios ausentes são ignorados.
type CriterioMatch struct {
	Metodo  string            `json:"metodo,omitempty"`
	Path    string            `json:"path,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    map[string]any    `json:"body,omitempty"`
}

// Requisicao representa os dados de entrada avaliados pelas Regras Mock.
type Requisicao struct {
	Metodo  string
	Path    string
	Headers map[string]string
	Body    []byte
}

// RegraMock representa uma regra vinculada a uma Integração.
type RegraMock struct {
	ID        int
	Nome      string
	Ativo     bool
	Criterios *CriterioMatch
	Resposta  RespostaMock
}

// ConfigCircuitBreaker define os parâmetros do Circuit Breaker de uma Integração.
type ConfigCircuitBreaker struct {
	LimiarFalhas             int `json:"limiar_falhas"`
	JanelaSegundos           int `json:"janela_segundos"`
	TempoRecuperacaoSegundos int `json:"tempo_recuperacao_segundos"`
}

// AvaliarRegras retorna a primeira Regra Mock ativa cujos critérios são
// todos satisfeitos pela requisição.
func AvaliarRegras(regras []RegraMock, req Requisicao) (*RegraMock, bool) {
	for i := range regras {
		if !regras[i].Ativo {
			continue
		}
		if BaterCriterios(regras[i].Criterios, req) {
			return &regras[i], true
		}
	}
	return nil, false
}

// BaterCriterios verifica se a requisição satisfaz todos os critérios presentes.
func BaterCriterios(c *CriterioMatch, req Requisicao) bool {
	if c == nil {
		return true
	}

	if c.Metodo != "" && !strings.EqualFold(c.Metodo, req.Metodo) {
		return false
	}

	if c.Path != "" && !correspondeGlob(c.Path, req.Path) {
		return false
	}

	if len(c.Headers) > 0 {
		for k, esperado := range c.Headers {
			obtido, ok := buscarHeaderInsensitive(req.Headers, k)
			if !ok || obtido != esperado {
				return false
			}
		}
	}

	if len(c.Body) > 0 {
		if len(req.Body) == 0 {
			return false
		}
		var doc any
		if err := json.Unmarshal(req.Body, &doc); err != nil {
			return false
		}
		for caminho, esperado := range c.Body {
			obtido, ok := avaliarJSONPath(doc, caminho)
			if !ok || !valoresIguais(obtido, esperado) {
				return false
			}
		}
	}

	return true
}

func buscarHeaderInsensitive(headers map[string]string, chave string) (string, bool) {
	for k, v := range headers {
		if strings.EqualFold(k, chave) {
			return v, true
		}
	}
	return "", false
}

// correspondeGlob casa um path contra um padrão glob suportando * (um segmento) e ** (zero ou mais segmentos).
func correspondeGlob(padrao, caminho string) bool {
	pSegs := dividirSegmentos(padrao)
	cSegs := dividirSegmentos(caminho)
	return casarSegmentos(pSegs, cSegs)
}

func dividirSegmentos(p string) []string {
	limpo := strings.Trim(p, "/")
	if limpo == "" {
		return nil
	}
	return strings.Split(limpo, "/")
}

func casarSegmentos(padrao, caminho []string) bool {
	if len(padrao) == 0 {
		return len(caminho) == 0
	}
	if padrao[0] == "**" {
		if casarSegmentos(padrao[1:], caminho) {
			return true
		}
		if len(caminho) > 0 {
			return casarSegmentos(padrao, caminho[1:])
		}
		return false
	}
	if len(caminho) == 0 {
		return false
	}
	if casarToken(padrao[0], caminho[0]) {
		return casarSegmentos(padrao[1:], caminho[1:])
	}
	return false
}

func casarToken(padrao, texto string) bool {
	if padrao == "*" || padrao == texto {
		return true
	}
	pi, ti := 0, 0
	starIdx, matchIdx := -1, 0
	for ti < len(texto) {
		if pi < len(padrao) && (padrao[pi] == texto[ti]) {
			pi++
			ti++
		} else if pi < len(padrao) && padrao[pi] == '*' {
			starIdx = pi
			matchIdx = ti
			pi++
		} else if starIdx != -1 {
			pi = starIdx + 1
			matchIdx++
			ti = matchIdx
		} else {
			return false
		}
	}
	for pi < len(padrao) && padrao[pi] == '*' {
		pi++
	}
	return pi == len(padrao)
}

// avaliarJSONPath resolve caminhos JSONPath simples como $.a.b, $.itens[0].sku, $.campo ou $['campo'].
func avaliarJSONPath(doc any, caminho string) (any, bool) {
	p := strings.TrimSpace(caminho)
	if !strings.HasPrefix(p, "$") {
		return nil, false
	}
	p = strings.TrimPrefix(p, "$")
	if p == "" {
		return doc, true
	}

	atual := doc
	for len(p) > 0 {
		switch p[0] {
		case '.':
			p = p[1:]
			fim := strings.IndexAny(p, ".[")
			var chave string
			if fim == -1 {
				chave = p
				p = ""
			} else {
				chave = p[:fim]
				p = p[fim:]
			}
			if chave == "" {
				return nil, false
			}
			m, ok := atual.(map[string]any)
			if !ok {
				return nil, false
			}
			val, existe := m[chave]
			if !existe {
				return nil, false
			}
			atual = val

		case '[':
			fecha := strings.IndexByte(p, ']')
			if fecha == -1 {
				return nil, false
			}
			token := strings.TrimSpace(p[1:fecha])
			p = p[fecha+1:]

			if (strings.HasPrefix(token, "'") && strings.HasSuffix(token, "'")) ||
				(strings.HasPrefix(token, "\"") && strings.HasSuffix(token, "\"")) {
				if len(token) < 2 {
					return nil, false
				}
				chave := token[1 : len(token)-1]
				m, ok := atual.(map[string]any)
				if !ok {
					return nil, false
				}
				val, existe := m[chave]
				if !existe {
					return nil, false
				}
				atual = val
			} else {
				idx, err := strconv.Atoi(token)
				if err != nil {
					return nil, false
				}
				arr, ok := atual.([]any)
				if !ok || idx < 0 || idx >= len(arr) {
					return nil, false
				}
				atual = arr[idx]
			}

		default:
			return nil, false
		}
	}

	return atual, true
}

func valoresIguais(a, b any) bool {
	if fa, okA := paraFloat(a); okA {
		if fb, okB := paraFloat(b); okB {
			return fa == fb
		}
	}
	return reflect.DeepEqual(a, b)
}

func paraFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

type estadoCircuitBreaker int

const (
	estadoFechado estadoCircuitBreaker = iota
	estadoAberto
	estadoHalfOpen
)

// CircuitBreaker mantém em memória o estado do Circuit Breaker de uma Integração.
type CircuitBreaker struct {
	mu       sync.Mutex
	config   ConfigCircuitBreaker
	estado   estadoCircuitBreaker
	falhas   []time.Time
	abertoEm time.Time
}

// NovoCircuitBreaker cria um Circuit Breaker em estado fechado com a configuração informada.
func NovoCircuitBreaker(config ConfigCircuitBreaker) *CircuitBreaker {
	return &CircuitBreaker{
		config: config,
		estado: estadoFechado,
	}
}

// AtualizarConfig atualiza os parâmetros do Circuit Breaker preservando o estado atual.
func (cb *CircuitBreaker) AtualizarConfig(config ConfigCircuitBreaker) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.config = config
}

// EstaAberto informa se o circuito está aberto no instante informado.
// Se o tempo de recuperação já expirou, transita para half-open e retorna false.
func (cb *CircuitBreaker) EstaAberto(agora time.Time) bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.config.LimiarFalhas <= 0 {
		return false
	}

	if cb.estado == estadoAberto {
		recuperacao := time.Duration(cb.config.TempoRecuperacaoSegundos) * time.Second
		if agora.Sub(cb.abertoEm) >= recuperacao {
			cb.estado = estadoHalfOpen
			return false
		}
		return true
	}

	return false
}

// RegistrarFalha registra uma falha na integração real no instante informado.
func (cb *CircuitBreaker) RegistrarFalha(agora time.Time) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.config.LimiarFalhas <= 0 {
		return
	}

	if cb.estado == estadoHalfOpen {
		cb.estado = estadoAberto
		cb.abertoEm = agora
		cb.falhas = nil
		return
	}

	janela := time.Duration(cb.config.JanelaSegundos) * time.Second
	limite := agora.Add(-janela)
	filtradas := cb.falhas[:0]
	for _, f := range cb.falhas {
		if !f.Before(limite) {
			filtradas = append(filtradas, f)
		}
	}
	cb.falhas = append(filtradas, agora)

	if len(cb.falhas) >= cb.config.LimiarFalhas {
		cb.estado = estadoAberto
		cb.abertoEm = agora
		cb.falhas = nil
	}
}

// RegistrarSucesso registra uma resposta bem-sucedida da integração real.
func (cb *CircuitBreaker) RegistrarSucesso() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.estado = estadoFechado
	cb.falhas = nil
}

// GerenciadorCircuitBreaker mantém em memória os Circuit Breakers por chave de Integração.
type GerenciadorCircuitBreaker struct {
	mu   sync.Mutex
	mapa map[string]*CircuitBreaker
}

// NovoGerenciadorCircuitBreaker cria um gerenciador vazio em memória.
func NovoGerenciadorCircuitBreaker() *GerenciadorCircuitBreaker {
	return &GerenciadorCircuitBreaker{
		mapa: make(map[string]*CircuitBreaker),
	}
}

// Obter retorna o Circuit Breaker da Integração identificada por chave,
// criando ou atualizando sua configuração se necessário.
func (g *GerenciadorCircuitBreaker) Obter(chave string, config ConfigCircuitBreaker) *CircuitBreaker {
	g.mu.Lock()
	defer g.mu.Unlock()

	cb, ok := g.mapa[chave]
	if !ok {
		cb = NovoCircuitBreaker(config)
		g.mapa[chave] = cb
		return cb
	}
	cb.AtualizarConfig(config)
	return cb
}

// TipoAcao representa a decisão tomada pelo Integration Mock para uma requisição.
type TipoAcao int

const (
	AcaoReal TipoAcao = iota
	AcaoMock
	AcaoNaoEncontrado
)

// Decisao descreve a ação que o proxy deve executar para uma requisição.
type Decisao struct {
	Tipo     TipoAcao
	Resposta RespostaMock
}

// DecidirAcao aplica as regras de Modo, avaliação de Regras Mock e Circuit Breaker
// (respeitando o Mock Padrão como pré-requisito para o circuito abrir).
func DecidirAcao(
	modo Modo,
	regras []RegraMock,
	req Requisicao,
	cb *CircuitBreaker,
	mockPadrao *RespostaMock,
	agora time.Time,
) Decisao {
	switch modo {
	case ModoReal:
		return Decisao{Tipo: AcaoReal}

	case ModoMock:
		if regra, ok := AvaliarRegras(regras, req); ok {
			return Decisao{Tipo: AcaoMock, Resposta: regra.Resposta}
		}
		return Decisao{Tipo: AcaoNaoEncontrado}

	default: // ModoHibrido
		if regra, ok := AvaliarRegras(regras, req); ok {
			return Decisao{Tipo: AcaoMock, Resposta: regra.Resposta}
		}
		if cb != nil && mockPadrao != nil && cb.EstaAberto(agora) {
			return Decisao{Tipo: AcaoMock, Resposta: *mockPadrao}
		}
		return Decisao{Tipo: AcaoReal}
	}
}
