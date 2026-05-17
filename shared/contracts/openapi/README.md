# OpenAPI

A spec OpenAPI 3.1 do **rolezin-edge** é gerada automaticamente pelo
NestJS Swagger no boot (`/docs/json`).

Em produção (CI), exportamos uma cópia versionada deste diretório (`edge.openapi.json`)
para clientes (Flutter SDK, parceiros) consumirem sem subir o serviço.

## Como exportar

```bash
cd apps/rolezin-edge
npm run openapi:export      # gera shared/contracts/openapi/edge.openapi.json
```

## Convenções

- Versionamento por path: `/v1/...`
- Erros seguem [error.schema.json](../errors/error.schema.json)
- Auth: header `Authorization: Bearer <access_token>`
- Internal service-to-service: header `X-Internal-Token`
