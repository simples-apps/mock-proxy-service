# Modelo híbrido relacional + JSON para dados de domínio

Os dados de cada entidade são divididos em dois grupos. Colunas relacionais guardam estrutura e relacionamentos: `id`, FKs, timestamps e campos usados em filtros ou joins. Uma coluna JSON guarda os dados voláteis — aqueles que mudam com frequência ou têm forma variável sem custo de migração de schema: critérios de match da **Regra Mock**, **Resposta Mock**, parâmetros do **Circuit Breaker** e **Mock Padrão**. Essa separação permite alterar os dados operacionais do serviço em runtime sem migrations de banco, mantendo integridade referencial onde ela importa.

A alternativa seria normalizar tudo em colunas relacionais, o que exigiria uma migration para cada novo critério de match ou campo de resposta — impraticável num serviço cujo propósito é flexibilidade de configuração em runtime.

## Consequências

- Queries dentro do JSON (ex: buscar regras pelo método HTTP) dependem de suporte do banco ao tipo JSON: `jsonb` no PostgreSQL e funções `json_*` no SQLite. O go-ent não gera código type-safe para campos JSON — esses campos são tratados como `map[string]interface{}` ou structs customizadas serializadas pelo pacote `nucleo`.
- Validação dos dados JSON é responsabilidade da camada de domínio, não do banco.
