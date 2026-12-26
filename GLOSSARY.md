# Mock Proxy Service

Serviço proxy em Go que orquestra requisições entre APIs com suporte a regras de mock dinâmicas e circuit breaker com fallback automático para base de mocks.

## Linguagem

**Integração**:
Registro que representa uma API externa — contém a chave de roteamento, a URL base e as configurações de **Circuit Breaker** e **Mock Padrão**. Toda requisição que chega ao serviço é roteada para uma **Integração** pela chave no path.
_Evitar_: API de destino, serviço externo, upstream

**Chave**:
Identificador único de uma **Integração**, usado como primeiro segmento do path de entrada (`/{chave}/{...endpoint}`). Imutável após o cadastro.
_Evitar_: prefixo, slug, alias

**Integration Mock**:
O componente central do serviço — recebe a requisição, identifica a **Integração** pela **Chave**, avalia a **Regra Mock** aplicável e decide se responde da **Base de Mocks** ou encaminha para a **Integração** real.
_Evitar_: proxy mock, mock service, interceptor

**Regra Mock**:
Configuração vinculada a uma **Integração** que define critérios de match (método, path, headers, body) e uma **Resposta Mock** a retornar quando todos os critérios são satisfeitos.
_Evitar_: mock rule, regra de mock, configuração de mock

**Critério de Match**:
Conjunto de condições que uma requisição deve satisfazer para acionar uma **Regra Mock**: método HTTP, path (exato ou glob), headers presentes com valor igual, e campos de body por JSONPath.
_Evitar_: filtro, condição de mock, regra de match

**Resposta Mock**:
Resposta fictícia composta por status HTTP, headers, body e latência simulada (`latencia_ms`). Usada tanto nas **Regras Mock** quanto no **Mock Padrão**.
_Evitar_: mock response, resposta fake, resposta simulada

**Mock Padrão**:
**Resposta Mock** cadastrada opcionalmente em uma **Integração**. Usada pelo **Circuit Breaker** quando este abre e nenhuma **Regra Mock** tem match para a requisição. Se ausente, o **Circuit Breaker** não abre — a requisição segue para a **Integração** real.
_Evitar_: fallback mock, mock default, resposta padrão

**Base de Mocks**:
Conjunto persistido de **Respostas Mock** prontas, acessadas pela **Integration Mock** quando uma **Regra Mock** é acionada ou o **Circuit Breaker** abre com **Mock Padrão** cadastrado.
_Evitar_: BD Mocks, mock database, mock store

**Circuit Breaker**:
Mecanismo por **Integração** que monitora falhas na integração real. Abre o circuito ao atingir `limiar_falhas` dentro de `janela_segundos`, permanecendo aberto por `tempo_recuperacao_segundos`. Com o circuito aberto, a requisição vai para a **Base de Mocks** se houver match ou **Mock Padrão**; caso contrário, segue para a **Integração** real.
_Evitar_: disjuntor, fallback automático

**Modo**:
Comportamento global ou por **Integração** que determina como as requisições são tratadas. Valores: `real` (ignora mocks), `mock` (nunca toca a integração real), `hibrido` (avalia **Regras Mock** primeiro, **Circuit Breaker** ativo).
_Evitar_: estratégia, configuração de ambiente, perfil

**Configuração Global**:
Registro único que define o **Modo** padrão do serviço inteiro, alterável em runtime via API ou UI.
_Evitar_: config global, settings, configuração do sistema
