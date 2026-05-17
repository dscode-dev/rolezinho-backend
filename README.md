# Rolezin — Backend

Primeira camada backend (V1) do Rolezin. Foco em fundação produção-grade:
**autenticação, usuários, grafo social, eventos e participação**.

---

## Arquitetura

```
┌───────────────────────────────────────────────────────────────┐
│  Clientes (Flutter App)                                       │
└────────────────────────┬──────────────────────────────────────┘
                         │ HTTPS / REST / JWT
                         ▼
┌───────────────────────────────────────────────────────────────┐
│  rolezin-edge  (NestJS)                                       │
│  ───────────────────────────                                  │
│  • Auth (OTP, JWT, refresh rotation, device binding)          │
│  • Users / Categories / Admin                                 │
│  • Validação, OpenAPI, rate limit, helmet                     │
│  • Proxy para o Core nos domínios social / events             │
└───┬───────────────────────────────────────────┬───────────────┘
    │ Prisma                                    │ HTTP interno
    │ (users, devices, sessions, otp,           │ X-Internal-Token
    │  categories, audit_logs)                  │ X-Actor-Id
    ▼                                           ▼
┌───────────────┐                       ┌──────────────────────┐
│  PostgreSQL   │ ◀───── pgx ────────── │ rolezin-core (Go)    │
└───────────────┘                       │ ──────────────────── │
        ▲                               │ • Events / Categories│
        │                               │ • Participation      │
┌───────────────┐                       │ • Social Graph       │
│    Redis      │ ◀───── go-redis ───── │ • Permissões         │
└───────────────┘                       │ • Futura realtime    │
        ▲                               │ • Futuro P2P hub     │
        │                               └─────────┬────────────┘
┌───────────────┐                                 │
│   RabbitMQ    │ ◀─── auth.* / event.* / social.* via amqp091
└───────────────┘
```

### Decisões fundamentais

1. **Edge é gateway**: única entrada pública. Faz auth, validação, throttling
   e proxy. Não conhece domínio profundo.
2. **Core é domínio**: regras de eventos, social, permissões. Não exposto
   à internet. Único cliente é o Edge (V1 HTTP, V2 gRPC).
3. **Ambos compartilham o mesmo Postgres**, mas com **donos claros**:
   - Edge owns: `users`, `user_devices`, `auth_sessions`, `otp_codes`,
     `categories`, `audit_logs`.
   - Core owns: `events`, `event_participants`, `followers`, `user_counters`.
   Schema migrations vivem no Core (fonte da verdade).
4. **RabbitMQ é fail-open em V1**: publicação não bloqueia transação.
   Para garantias at-least-once, próxima onda adota Transactional Outbox.
5. **Redis** cobre sessões cacheadas, rate limit e locks distribuídos.
6. **P2P não está aqui** — mas os pontos de entrada estão preparados:
   `event.participation.joined` carrega tudo que um futuro gateway P2P
   precisa pra anunciar presença local.

---

## Estrutura

```
rolezin-backend/
├── apps/
│   └── rolezin-edge/                NestJS — auth, CRUDs, admin
│       ├── src/
│       │   ├── modules/             auth, users, social, events, categories, admin, health
│       │   ├── common/              decorators, guards, filters
│       │   ├── config/              AppConfig tipado
│       │   └── infra/               prisma, redis, rabbitmq, core-client
│       ├── prisma/schema.prisma     introspecção do schema (gerado via `prisma db pull`)
│       ├── Dockerfile
│       └── package.json
│
├── services/
│   └── rolezin-core/                Go — domínio principal
│       ├── cmd/core/main.go         bootstrap
│       ├── internal/
│       │   ├── domain/              entidades + ports (event, social, participation, user)
│       │   ├── app/                 casos de uso (eventsvc, socialsvc, ...)
│       │   ├── infra/               pg, redis, rabbitmq adapters
│       │   ├── transport/http/      router + handlers + middleware
│       │   └── platform/            config, logger, errors
│       ├── migrations/              SQL up/down — fonte da verdade do schema
│       ├── Dockerfile
│       └── go.mod
│
├── workers/                         (placeholder — consumers virão depois)
│
├── infra/
│   ├── postgres/init.sql            extensões + bootstrap
│   ├── grafana/  prometheus/        (futuro)
│   └── docker/                      (futuro: nginx, etc.)
│
├── shared/
│   ├── contracts/
│   │   ├── events/                  JSON Schemas dos eventos RabbitMQ
│   │   ├── errors/                  ErrorResponse schema
│   │   └── openapi/                 export do OpenAPI do Edge
│   └── proto/                       (futuro gRPC)
│
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

---

## Setup local

### Pré-requisitos

- Docker + Docker Compose
- Node 20+ (para rodar Edge fora do compose)
- Go 1.23+ (para rodar Core fora do compose)
- `golang-migrate` (opcional, pra rodar migrations manualmente)

### Subir a stack

```bash
# 1) Copia variáveis
cp .env.example .env
cp apps/rolezin-edge/.env.example apps/rolezin-edge/.env
cp services/rolezin-core/.env.example services/rolezin-core/.env

# 2) Sobe tudo
make up
# (ou: docker compose up -d)

# 3) Aplica migrations
docker run --rm \
  --network rolezin_default \
  -v "$(pwd)/services/rolezin-core/migrations:/migrations" \
  migrate/migrate \
  -path /migrations \
  -database "postgres://rolezin:rolezin@postgres:5432/rolezin?sslmode=disable" \
  up

# 4) Gera o Prisma Client (introspecta o schema atual)
cd apps/rolezin-edge && npm install && npx prisma db pull && npx prisma generate
```

### Sanidade

| Serviço | URL |
|---|---|
| Edge API | http://localhost:3000 |
| Edge OpenAPI | http://localhost:3000/docs |
| Core (interno) | http://localhost:8080 |
| Rabbit Mgmt | http://localhost:15672  (rolezin / rolezin) |
| Postgres | localhost:5432 (rolezin / rolezin / rolezin) |

```bash
# liveness
curl http://localhost:3000/v1/health/liveness
# readiness (checa db + redis)
curl http://localhost:3000/v1/health/readiness
```

---

## Endpoints V1

Base: `http://localhost:3000/v1`

### Auth (público)
| Method | Path | Descrição |
|---|---|---|
| POST | `/auth/otp/request` | Envia OTP por SMS (stub em dev imprime no log do edge) |
| POST | `/auth/login` | Verifica OTP e devolve tokens |
| POST | `/auth/register` | Cria conta + OTP + tokens |
| POST | `/auth/refresh` | Rotaciona refresh token |
| POST | `/auth/logout` | Revoga refresh corrente |

### Users (autenticado)
| Method | Path |
|---|---|
| GET | `/users/me` |
| PATCH | `/users/me` |
| PATCH | `/users/me/handle` |
| GET | `/users/:handle` (público) |

### Social (autenticado — proxy → Core)
| Method | Path |
|---|---|
| POST | `/social/follow/:userId` |
| DELETE | `/social/follow/:userId` |
| GET | `/social/:userId/followers` |
| GET | `/social/:userId/following` |

### Events (autenticado — proxy → Core)
| Method | Path |
|---|---|
| POST | `/events` |
| GET | `/events/nearby?latitude=&longitude=&radius_km=` |
| GET | `/events/:id` |
| PATCH | `/events/:id` |
| DELETE | `/events/:id` |
| POST | `/events/:id/participation` |
| DELETE | `/events/:id/participation` |
| POST | `/events/:id/ban/:userId` |

### Catalog (público / autenticado)
| Method | Path |
|---|---|
| GET | `/categories` |

### Admin
| Method | Path |
|---|---|
| GET | `/admin/users/recent` |
| POST | `/admin/users/:id/suspend` |
| GET | `/admin/audit-logs` |

### Health (público)
| Method | Path |
|---|---|
| GET | `/health/liveness` |
| GET | `/health/readiness` |

---

## Eventos RabbitMQ (V1)

Exchange: **`rolezin.events`** (topic, durable). DLX: `rolezin.dlx`.

Envelope padrão em [shared/contracts/events/envelope.schema.json](./shared/contracts/events/envelope.schema.json):

| event_type | Producer |
|---|---|
| `auth.user.logged_in` | edge |
| `auth.user.logged_out` | edge |
| `social.follow.created` | core |
| `social.follow.removed` | core |
| `event.created` | core |
| `event.updated` | core |
| `event.participation.joined` | core |
| `event.participation.left` | core |

Nenhum consumer obrigatório agora. Workers virão em ondas seguintes
(auditoria, notificações push, futuro fan-out de feed).

---

## Convenções

### Erros
Todo erro segue o contrato:
```json
{ "error": { "code": "STRING_STABLE", "message": "Humana", "details": {}, "trace_id": "..." } }
```
Esquema canônico em [shared/contracts/errors/error.schema.json](./shared/contracts/errors/error.schema.json).

### Auth
- Access token: JWT (HS256), 15 min, header `Authorization: Bearer ...`
- Refresh token: opaque random base64url, armazenado como argon2 hash
- Cada refresh é vinculado a (user, device); rotação incrementa `refresh_token_version`
- Uso de refresh revogado = revogar família inteira (TODO em V2 quando
  reuse detection for crítico)

### Service-to-service
Edge → Core sempre com:
- `X-Internal-Token: <segredo compartilhado>`
- `X-Actor-Id: <uuid do usuário autenticado>`
- `X-Request-Id: <trace id>`

### Versionamento de API
URI versioning (`/v1/...`). Quebra de contrato → bump pra `/v2`.

### Datas
Sempre ISO 8601 UTC.

---

## Produção

### Antes de subir

- [ ] Trocar `JWT_ACCESS_SECRET`, `CORE_INTERNAL_TOKEN`, senhas do Postgres/Rabbit
      por valores aleatórios fortes (≥ 48 chars). Armazenar em secret manager.
- [ ] `OTP_DRIVER=twilio` (ou outro provider real) e configurar credenciais.
- [ ] Rodar migrations via pipeline CI antes do release de imagem.
- [ ] Habilitar TLS no Postgres (`sslmode=require`).
- [ ] Configurar managed Redis com persistência apropriada.
- [ ] Subir Rabbit em cluster ou usar CloudAMQP.
- [ ] Configurar log shipper (Loki / DataDog / CloudWatch) — formato JSON.
- [ ] `helmet` com CSP customizada quando expor admin web.
- [ ] HPA / autoscaling nos pods Edge.
- [ ] PgBouncer entre serviços e Postgres pra controlar conexões.

### Observabilidade (próximas ondas)

- Métricas Prometheus em `/metrics` (Edge + Core)
- Traces OpenTelemetry com `trace_id` propagado em todos eventos/headers
- Dashboards Grafana em `infra/grafana`
- Alertas via Alertmanager

### Backups & DR

- Postgres com PITR (point-in-time recovery)
- Snapshots diários do Redis (quando virar source-of-truth pra sessão)
- Rabbit em cluster (Quorum queues) ou CloudAMQP

---

## Próximas ondas (NÃO está no escopo deste PR)

| Tema | Notas |
|---|---|
| WebSocket | Chat de evento, presença, notificações em tempo real |
| Worker outbox | Garantia at-least-once dos eventos de domínio |
| gRPC | Substitui HTTP entre Edge e Core |
| Media | S3 + signed URLs + ffmpeg pra transcodificação |
| Feed fan-out | Worker que consome `event.*` + `social.*` e materializa timelines |
| P2P gateway | Anuncia presença, distribui mídia local, gossip de chat |
| OAuth providers | Login Apple/Google adicional ao OTP |
| Push notifications | FCM/APNS via worker dedicado |
