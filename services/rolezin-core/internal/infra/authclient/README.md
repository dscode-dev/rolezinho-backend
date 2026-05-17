# authclient (placeholder)

Quando o Core precisar consultar o Edge (ex.: revogação reversa, claims
extras), o cliente HTTP fica aqui. Para V1 o Core só recebe o `X-Actor-Id`
no header injetado pelo Edge — não precisa chamar de volta.
