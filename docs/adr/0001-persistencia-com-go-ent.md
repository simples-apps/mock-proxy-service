# Persistência com go-ent

Usamos [entgo.io/ent](https://entgo.io) como framework de persistência em Go. A **Base de Mocks** e as **Regras Mock** precisam de um modelo relacional com migrações gerenciadas; `ent` oferece geração de código a partir de schema Go, o que mantém o modelo de domínio como fonte de verdade sem SQL manual. A alternativa direta seria GORM, mas `ent` gera código type-safe em vez de usar `interface{}`, o que reduz erros em runtime e facilita a leitura do modelo por agentes e desenvolvedores.

## Opções consideradas

- **GORM**: mais popular, mas geração de queries via reflection aumenta risco de erros silenciosos em runtime.
- **SQL manual**: máximo controle, mas impraticável para manter migrações e o modelo em sincronia em um serviço que evolui rápido.
