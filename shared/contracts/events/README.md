# Contratos de eventos — RabbitMQ

Padrão de envelope:

```json
{
  "event_id":    "uuid",
  "event_type":  "string",
  "occurred_at": "ISO8601",
  "producer":    "rolezin-edge | rolezin-core",
  "version":     1,
  "payload":     { ... }
}
```

## Regras

- **event_id** é sempre único (idempotência de consumers).
- **version** começa em 1 e segue versionamento por contrato.
- **producer** identifica o serviço que publicou.
- **occurred_at** é o instante real do fato, não o de publicação.

## Topology

| Exchange         | Tipo  | Durable | Descrição                                    |
|------------------|-------|---------|----------------------------------------------|
| `rolezin.events` | topic | yes     | Hub geral de eventos de domínio              |
| `rolezin.dlx`    | topic | yes     | Dead-letter exchange (mensagens com retry esgotado) |

Routing keys seguem o padrão `<domain>.<entity>.<verb>`, batendo com `event_type`.

## Eventos V1

| event_type                       | Producer       | Payload schema                          |
|----------------------------------|----------------|------------------------------------------|
| `auth.user.logged_in`            | rolezin-edge   | [auth.user.logged_in.json](./auth.user.logged_in.json) |
| `auth.user.logged_out`           | rolezin-edge   | [auth.user.logged_out.json](./auth.user.logged_out.json) |
| `social.follow.created`          | rolezin-core   | [social.follow.created.json](./social.follow.created.json) |
| `social.follow.removed`          | rolezin-core   | [social.follow.removed.json](./social.follow.removed.json) |
| `event.created`                  | rolezin-core   | [event.created.json](./event.created.json) |
| `event.updated`                  | rolezin-core   | [event.updated.json](./event.updated.json) |
| `event.participation.joined`     | rolezin-core   | [event.participation.joined.json](./event.participation.joined.json) |
| `event.participation.left`       | rolezin-core   | [event.participation.left.json](./event.participation.left.json) |

## Consumers (V1)

Nenhum worker é obrigatório agora. Apenas registramos os eventos pra que:

1. Auditoria possa ouvir tudo e gravar em `audit_logs`.
2. O futuro feed possa fan-out posts/eventos pra seguidores.
3. O futuro hub P2P possa anunciar presença ao receber `event.participation.joined`.
