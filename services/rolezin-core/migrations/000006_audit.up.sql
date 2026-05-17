-- Audit log para ações administrativas e eventos sensíveis.
-- Não é o "histórico de mensagens" — esse virá em outra tabela quando o
-- módulo de chat for adicionado.
--
-- metadata é JSONB pra registrar contexto arbitrário sem precisar mudar
-- schema toda vez. Indexamos GIN pra busca por chaves.

CREATE TABLE audit_logs (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  actor_id        UUID REFERENCES users(id) ON DELETE SET NULL,
  action          TEXT NOT NULL,
  entity_type     TEXT NOT NULL,
  entity_id       UUID,
  ip_address      INET,
  user_agent      TEXT,
  metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_logs_actor_idx ON audit_logs(actor_id);
CREATE INDEX audit_logs_entity_idx ON audit_logs(entity_type, entity_id);
CREATE INDEX audit_logs_created_idx ON audit_logs(created_at DESC);
CREATE INDEX audit_logs_metadata_gin ON audit_logs USING gin (metadata);
