# rolezin-core

Domínio principal (**Go 1.23 + chi + pgx + go-redis + amqp091**).

Responsabilidades:

- Eventos (CRUD, busca por proximidade via earthdistance)
- Participação (join/leave/ban, contadores)
- Grafo social (follow/unfollow, listagens paginadas)
- Permissões de domínio
- Publicação de eventos de domínio no Rabbit

Não conhece HTTP público / auth / OTP — só recebe requests do Edge via
HTTP interno autenticado com `X-Internal-Token`.

## Layout (clean-ish architecture)

```
cmd/core/main.go            bootstrap
internal/
├── domain/                 entidades + ports (Repository interfaces)
│   ├── event/
│   ├── participation/
│   ├── social/
│   ├── user/
│   └── shared/
├── app/                    casos de uso (service layer)
│   ├── eventsvc/
│   ├── participationsvc/
│   ├── socialsvc/
│   └── usersvc/
├── infra/                  adapters
│   ├── pg/                 pgxpool + repositórios
│   ├── redis/
│   └── rabbitmq/           publisher
├── transport/
│   ├── http/               chi router + handlers + middleware
│   └── grpc/               (futuro)
└── platform/
    ├── config/             env tipado
    ├── logger/             zerolog
    └── errors/             AppError tipado → códigos estáveis
```

## Desenvolvimento

```bash
go run ./cmd/core
```

Variáveis em `.env.example`.

## Migrations

Vivem em `migrations/` — fonte da verdade do schema. Executar com
`golang-migrate`:

```bash
brew install golang-migrate
export DATABASE_URL=postgres://rolezin:rolezin@localhost:5432/rolezin?sslmode=disable
migrate -path migrations -database "$DATABASE_URL" up
```

## Eventos publicados

| Tipo | Quando |
|---|---|
| `social.follow.created` | follow novo |
| `social.follow.removed` | unfollow |
| `event.created` | criação de rolê |
| `event.updated` | update / cancelamento |
| `event.participation.joined` | join/state mudou |
| `event.participation.left` | leave / ban |

Schemas em `../../shared/contracts/events/`.

## API interna

Tudo abaixo exige `X-Internal-Token` + `X-Actor-Id` (UUID do usuário):

| Method | Path |
|---|---|
| GET    | `/internal/v1/social/:userId/followers` |
| GET    | `/internal/v1/social/:userId/following` |
| POST   | `/internal/v1/social/follow/:userId` |
| DELETE | `/internal/v1/social/follow/:userId` |
| POST   | `/internal/v1/events` |
| GET    | `/internal/v1/events/nearby` |
| GET    | `/internal/v1/events/:id` |
| PATCH  | `/internal/v1/events/:id` |
| DELETE | `/internal/v1/events/:id` |
| POST   | `/internal/v1/events/:id/participation` |
| DELETE | `/internal/v1/events/:id/participation` |
| POST   | `/internal/v1/events/:id/ban/:userId` |

Health (públicos):

| Method | Path |
|---|---|
| GET | `/healthz` |
| GET | `/readyz` |

## Testes

Tabela vazia por enquanto. Padrão recomendado quando começarmos:

- `*_test.go` ao lado dos serviços de domínio (testify), com repositórios
  fakes implementando os ports.
- Testes de integração em `internal/infra/pg/*_test.go` rodando contra
  um Postgres efêmero (testcontainers-go).
