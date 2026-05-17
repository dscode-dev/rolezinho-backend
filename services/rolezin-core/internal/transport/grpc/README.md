# gRPC (futuro)

Em V2, substituir HTTP interno entre Edge e Core por gRPC:

- `.proto` em `shared/proto/`
- Servidor inicializado em `cmd/core` ao lado do HTTP
- Edge passa a usar cliente gerado a partir do mesmo proto

Mantemos HTTP no V1 pra reduzir fricção (sem codegen, sem tooling extra)
e porque o tráfego inicial é baixo.
