# Dois modos de banco: local (SQLite) e compartilhado (PostgreSQL)

O serviço suporta dois drivers de banco selecionados pela variável de ambiente `DB_MODE`:

- `local`: SQLite com arquivo local. Zero infra, ideal para desenvolvimento e testes isolados.
- `shared`: PostgreSQL. Suporta múltiplas instâncias do serviço apontando para o mesmo banco, adequado para ambientes de equipe.

A string de conexão é fornecida por `DB_DSN` em ambos os modos. O go-ent suporta os dois drivers nativamente.

A motivação é que o serviço tem dois perfis de uso radicalmente diferentes: um desenvolvedor testando integrações localmente não deve precisar de Docker ou infra compartilhada; uma equipe usando o serviço como infraestrutura de testes precisa de um estado consistente entre máquinas.

## Considerações

- O schema go-ent deve ser compatível com ambos os drivers. Tipos específicos de um driver (ex: `jsonb` do PostgreSQL) não devem ser usados no schema; a coluna JSON é declarada como `json.RawMessage` e o banco a trata como texto no SQLite e como `jsonb` no PostgreSQL via configuração do driver.
- Migrações são executadas na inicialização (`ent.Schema.Create`) em ambos os modos.
