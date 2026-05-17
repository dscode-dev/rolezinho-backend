# rolezin-edge

Edge API do Rolezin — **NestJS 10 + Prisma + Redis + RabbitMQ**.

Responsabilidades:

- Auth (OTP via SMS, JWT, refresh rotation, device binding)
- Users, Categories, Admin (CRUDs leves)
- Validação de payloads / contratos / DTOs
- OpenAPI / Swagger automático
- Rate limit, helmet, CORS
- Proxy pra `rolezin-core` em rotas de domínio (events, social)

Não conhece regras de domínio profundas — quando o caminho exige
permissões, queries geográficas ou contagem em escala, encaminha pro
Core via `CoreClient`.

## Desenvolvimento

```bash
npm install
npm run start:dev
```

`.env` está em `.env.example` — copiar e ajustar antes de rodar.

### Tarefas comuns

```bash
npm run start:dev          # watch
npm run lint
npm run test
npm run openapi:export     # gera shared/contracts/openapi/edge.openapi.json
npx prisma db pull         # introspecta o schema do banco
npx prisma generate        # gera o cliente tipado
npx prisma studio          # GUI do banco
```

## Estrutura

```
src/
├── main.ts                 bootstrap (helmet, swagger, pipes globais)
├── app.module.ts
├── config/app.config.ts    .env tipado
├── common/
│   ├── decorators/         @CurrentUser, @Public
│   ├── filters/            AllExceptionsFilter
│   └── guards/             JwtAuthGuard
├── infra/
│   ├── prisma/             PrismaService + module
│   ├── redis/              RedisService (cache, locks, rate)
│   ├── rabbitmq/           RabbitService (publisher fail-open)
│   └── core-client/        HTTP client tipado pro Core
└── modules/
    ├── auth/               OTP, tokens, login/register/refresh/logout
    ├── users/              perfil próprio + público por handle
    ├── social/             proxy → Core
    ├── events/             proxy → Core
    ├── categories/         lookup table editável
    ├── admin/              endpoints admin (allowlist por handle em V1)
    └── health/             liveness/readiness
```

## Testes

Estrutura preparada para Jest + supertest. Adicionar e2e em `test/`
quando a primeira feature ganhar fluxo crítico (`auth e2e` é o candidato
natural).
