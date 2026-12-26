# Mock Proxy Service

Serviço proxy em Go que orquestra requisições entre APIs com suporte a regras de mock dinâmicas e circuit breaker com fallback automático para base de mocks.

## Linguagem

**Regra Mock**:
Configuração que define quando e como uma requisição deve ser interceptada e respondida com dados fictícios, em vez de ser encaminhada para a integração real.
_Evitar_: mock rule, regra de mock, configuração de mock

**Integration Mock**:
O componente central do serviço — recebe a requisição da API de origem, avalia a **Regra Mock** aplicável e decide se encaminha para a integração real ou retorna da **Base de Mocks**.
_Evitar_: proxy mock, mock service, interceptor

**Base de Mocks**:
Repositório persistido de respostas fictícias prontas para uso quando a **Regra Mock** é acionada ou o **Circuit Breaker** abre.
_Evitar_: BD Mocks, mock database, mock store

**Circuit Breaker**:
Mecanismo que monitora falhas na integração real e, ao atingir o limiar configurado, abre o circuito e redireciona as requisições automaticamente para a **Base de Mocks**.
_Evitar_: disjuntor, fallback automático

**Integração**:
A API externa real para a qual o serviço encaminha requisições quando nenhuma **Regra Mock** está ativa e o **Circuit Breaker** está fechado.
_Evitar_: API de destino, serviço externo, upstream
