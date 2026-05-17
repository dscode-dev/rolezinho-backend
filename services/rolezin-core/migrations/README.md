# Migrations — rolezin-core

Migrations vivem aqui (não no Edge) porque o **Core é o dono do schema**.
O Edge introspecta com `prisma db pull` para gerar tipos.

## Convenção de nomes

```
0000NN_<short_name>.up.sql
0000NN_<short_name>.down.sql
```

Cada `up` deve ser **idempotente** quando razoável (use `IF NOT EXISTS`).

## Executando

V1 usa **golang-migrate** rodando direto no host de dev:

```bash
brew install golang-migrate
export DATABASE_URL=postgres://rolezin:rolezin@localhost:5432/rolezin?sslmode=disable
migrate -path services/rolezin-core/migrations -database "$DATABASE_URL" up
```

Em produção o pipeline CI roda essas migrations antes do deploy do Core
(separadamente do release de imagem). Nunca rodar `migrate down` em prod
sem aprovação.
