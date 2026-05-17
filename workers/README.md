# Workers

Placeholder. Cada worker consumirá um subconjunto de eventos do
`rolezin.events` exchange. Candidatos imediatos quando o V1 estiver
estável:

- **audit-worker** — escuta `*.*.*` e materializa em `audit_logs` (cobertura ampla pra forense).
- **push-worker** — `event.participation.joined` + `social.follow.created` → FCM/APNS.
- **feed-fanout-worker** — assina `event.created`/`vibe.created` (futuro)
  e materializa timelines por usuário em Redis.
- **otp-sender-worker** — extrai o envio de SMS do hot path do Edge,
  consumindo `auth.otp.requested` (próxima versão do contrato).

Estrutura sugerida:

```
workers/
├── audit-worker/      Go ou Node, mesma codebase, micro CLI
└── push-worker/
```
