# Mock Proxy Service

Serviço proxy em Go que orquestra requisições entre APIs com suporte a **Regras Mock** dinâmicas, **Circuit Breaker** por **Integração** e fallback automático para **Mock Padrão**.

> **Tutorial interativo (GitHub Pages):** [simples-apps.github.io/mock-proxy-service](https://simples-apps.github.io/mock-proxy-service/) (fonte em [`docs/index.html`](docs/index.html))
>
> **Baixar versões prontas:** [Releases do GitHub](https://github.com/simples-apps/mock-proxy-service/releases) — escolha o executável para macOS, Linux ou Windows.

## Visão geral

O serviço recebe requisições em `/{chave}/{...endpoint}`, identifica a **Integração** pela **Chave** no path e delega a decisão ao **Integration Mock**:

- **Configuração em runtime**: altere o **Modo** global (`real`, `mock`, `hibrido`), cadastre **Integrações** e ative/desative **Regras Mock** via API REST ou interface web (HTMX) sem reiniciar o serviço.
- **Critérios de Match flexíveis**: método HTTP exato, path exato ou glob (`*` e `**`), headers (case-insensitive) e campos de body via JSONPath (`$.a.b`, `$.itens[0].sku`).
- **Resposta Mock configurável**: status HTTP, headers, body e latência simulada (`latencia_ms`).
- **Circuit Breaker em memória**: monitora falhas da **Integração** real por janela de tempo e só abre o circuito se houver **Mock Padrão** cadastrado (veja [ADR-0005](docs/adr/0005-mock-padrao-como-prereq-circuit-breaker.md)).
- **Persistência plugável**: SQLite local (padrão) ou PostgreSQL compartilhado via `go-ent`.

---

## Arquitetura da solução

```mermaid
flowchart LR
    Cliente["Cliente / API Consumidora"]
    Operador["Dev / QA (Navegador)"]

    subgraph Serviço["mock-proxy-service (Go Fiber)"]
        API["api<br/>REST /api/v1/*<br/>Proxy /{chave}/*"]
        UI["ui (opcional via --ui)<br/>Go Templ + HTMX"]
        Nucleo["nucleo<br/>Integration Mock<br/>Regras Mock + Modo"]
        CB["Circuit Breaker<br/>(em memória por Chave)"]
        Infra["infraestrutura<br/>go-ent"]
    end

    DB[("Banco de Dados<br/>SQLite (local) ou<br/>PostgreSQL (shared)")]
    Real["Integração Real<br/>(url_base)"]

    Cliente -->|"ANY /{chave}/{endpoint}"| API
    Cliente -->|"REST /api/v1/*"| API
    Operador -->|"GET / e /ui/*"| UI

    API --> Nucleo
    Nucleo --> CB
    API --> Infra
    UI --> Infra
    Infra --> DB

    API -.->|"Modo real / hibrido sem match"| Real
```

### Fluxo de decisão do Integration Mock

```mermaid
flowchart TD
    Req["Requisição recebida<br/>ANY /{chave}/{endpoint}"] --> Busca["Buscar Integração pela Chave"]
    Busca --> Existe{"Encontrada?"}
    Existe -->|"Não"| E404A["404 Integração não encontrada"]
    Existe -->|"Sim"| Modo["Resolver Modo<br/>(Integração > Global)"]

    Modo -->|"real"| Forward["Encaminhar para<br/>Integração real (url_base)"]
    Modo -->|"mock"| AvaliaMock["Avaliar Regras Mock ativas"]
    AvaliaMock --> MatchMock{"Deu match?"}
    MatchMock -->|"Sim"| RespMock["Retornar Resposta Mock<br/>(aplica latencia_ms)"]
    MatchMock -->|"Não"| E404B["404 Nenhuma regra satisfez"]

    Modo -->|"hibrido"| AvaliaHib["Avaliar Regras Mock ativas"]
    AvaliaHib --> MatchHib{"Deu match?"}
    MatchHib -->|"Sim"| RespMock
    MatchHib -->|"Não"| CheckCB{"Tem Mock Padrão e<br/>Circuit Breaker aberto?"}
    CheckCB -->|"Sim"| RespPadrao["Retornar Mock Padrão<br/>(aplica latencia_ms)"]
    CheckCB -->|"Não"| Forward

    Forward --> Status{"Falha de rede<br/>ou HTTP 5xx?"}
    Status -->|"Sim (com Mock Padrão)"| RegFalha["Registrar falha no<br/>Circuit Breaker"]
    Status -->|"Não (com Mock Padrão)"| RegOk["Registrar sucesso no<br/>Circuit Breaker"]
    RegFalha --> RetReal["Retornar resposta da<br/>Integração real"]
    RegOk --> RetReal
```

---

## Como executar

### Pré-requisitos

- Go `1.26+`

Instale o Go pelo [site oficial](https://go.dev/dl/) e escolha o instalador correspondente ao seu sistema: pacote `.pkg` para macOS, pacote Linux (`.tar.gz` ou o gerenciador da distribuição) ou instalador `.msi` para Windows. Siga as instruções da página e confirme com `go version`.

Se preferir não instalar o Go, baixe o executável da sua plataforma na página de [Releases](https://github.com/simples-apps/mock-proxy-service/releases), extraia o arquivo e execute `mock-proxy-service` (no Windows, `mock-proxy-service.exe`). O serviço escuta na porta `3000`; use `--ui` para abrir a interface web. Mantenha o executável e o diretório de trabalho juntos para que o banco SQLite local seja criado no local esperado.

### Executar a partir do código-fonte

Clone o repositório e entre na pasta:

```bash
git clone https://github.com/simples-apps/mock-proxy-service.git
cd mock-proxy-service
```

### Modo API-only (padrão)

```bash
go run .
```

O serviço sobe em `http://localhost:3000` com `GET /` retornando `200 OK` (health check).

### Modo com interface web (`--ui`)

```bash
go run . --ui
```

A interface Go Templ + HTMX fica disponível em `http://localhost:3000/`.

### Configuração de banco de dados

| Variável | Valores | Padrão | Descrição |
|---|---|---|---|
| `DB_MODE` | `local`, `shared` | `local` | `local` usa SQLite; `shared` usa PostgreSQL. |
| `DB_DSN` | string de conexão | `file:mock-proxy.db?cache=shared&_fk=1` (no modo `local`) | Obrigatório quando `DB_MODE=shared`. |

Exemplo com PostgreSQL:

```bash
DB_MODE=shared DB_DSN="postgres://usuario:senha@localhost:5432/mock_proxy?sslmode=disable" go run . --ui
```

---

## Endpoints principais

### Configuração Global

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/v1/configuracao` | Retorna o **Modo** global atual (`real`, `mock`, `hibrido`). |
| `PUT` | `/api/v1/configuracao` | Atualiza o **Modo** global em runtime. |

### Integrações

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/v1/integracoes` | Lista todas as **Integrações**. |
| `POST` | `/api/v1/integracoes` | Cadastra nova **Integração** (`chave`, `url_base`, `modo`, `circuit_breaker`, `mock_padrao`). |
| `GET` | `/api/v1/integracoes/{id}` | Retorna uma **Integração**. |
| `PUT` | `/api/v1/integracoes/{id}` | Atualiza uma **Integração** (`chave` é imutável). |
| `DELETE` | `/api/v1/integracoes/{id}` | Remove uma **Integração** e suas **Regras Mock** vinculadas. |

### Regras Mock

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/v1/integracoes/{id}/regras-mock` | Lista as **Regras Mock** de uma **Integração**. |
| `POST` | `/api/v1/integracoes/{id}/regras-mock` | Cadastra nova **Regra Mock** (`nome`, `ativo`, `criterios`, `resposta`). |
| `GET` | `/api/v1/integracoes/{id}/regras-mock/{regra_id}` | Retorna uma **Regra Mock**. |
| `PUT` | `/api/v1/integracoes/{id}/regras-mock/{regra_id}` | Atualiza uma **Regra Mock**. |
| `DELETE` | `/api/v1/integracoes/{id}/regras-mock/{regra_id}` | Remove uma **Regra Mock**. |
| `PATCH` | `/api/v1/integracoes/{id}/regras-mock/{regra_id}/ativar` | Ativa a **Regra Mock** em runtime. |
| `PATCH` | `/api/v1/integracoes/{id}/regras-mock/{regra_id}/desativar` | Desativa a **Regra Mock** em runtime. |

### Proxy

| Método | Rota | Descrição |
|---|---|---|
| `ANY` | `/{chave}/{...endpoint}` | Aplica o **Integration Mock** para a **Integração** identificada pela **Chave**. |

A collection Postman completa (com exemplos de request e response para todos os endpoints) está em [docs/postman/mock-proxy-service.json](docs/postman/mock-proxy-service.json).

---

## Modos de operação

| Modo | Comportamento |
|---|---|
| `real` | Ignora **Regras Mock** e **Circuit Breaker**; sempre encaminha para a **Integração** real. |
| `mock` | Nunca chama a **Integração** real; retorna a primeira **Regra Mock** ativa com match ou `404`. |
| `hibrido` | Avalia **Regras Mock** primeiro; sem match, verifica o **Circuit Breaker** (se houver **Mock Padrão**) ou encaminha para a **Integração** real. |

O **Modo** configurado na **Integração** sempre sobrescreve o **Modo** da **Configuração Global**.

---

## Estrutura de pacotes

```text
/
├── GLOSSARY.md                # Linguagem ubíqua do domínio
├── main.go                    # Entrypoint com flag --ui e bootstrap do cliente go-ent
├── nucleo/                    # Domínio: Modo, Critério de Match, Regras Mock, Circuit Breaker
├── api/                       # Servidor Go Fiber, API REST (/api/v1/*) e Proxy (/{chave}/*)
├── infraestrutura/            # Persistência go-ent (SQLite local / PostgreSQL shared) e schemas
├── ui/                        # Interface web Go Templ + HTMX (opcional via --ui)
└── docs/
    ├── adr/                   # Architecture Decision Records
    ├── agents/                # Convenções para agentes
    └── postman/               # Collection Postman do MVP
```

---

## Desenvolvimento e testes

```bash
go vet ./...
go build ./...
go test -v ./...
```

Ao editar arquivos `.templ` em `ui/`, regenere o código Go com:

```bash
go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate
```

---

## Documentação complementar

- [GLOSSARY.md](GLOSSARY.md) — termos do domínio e vocabulário recomendado.
- [docs/adr/](docs/adr/) — decisões arquiteturais:
  - [0001 — Persistência com go-ent](docs/adr/0001-persistencia-com-go-ent.md)
  - [0002 — Modo de inicialização com flag `--ui`](docs/adr/0002-modo-de-inicializacao-com-flag.md)
  - [0003 — Modelo híbrido relacional + JSON](docs/adr/0003-modelo-hibrido-relacional-json.md)
  - [0004 — Modos de banco local e compartilhado](docs/adr/0004-modos-de-banco-local-e-compartilhado.md)
  - [0005 — Mock Padrão como pré-requisito do Circuit Breaker](docs/adr/0005-mock-padrao-como-prereq-circuit-breaker.md)
