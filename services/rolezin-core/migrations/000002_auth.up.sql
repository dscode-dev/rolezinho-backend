-- Auth tables — owned pelo rolezin-edge.
--
-- user_devices:    cada cliente Flutter tem um device_id; o app envia esse
--                  device_id no login para vincular o refresh token.
-- auth_sessions:   uma por device ativo. Armazenamos somente o HASH do
--                  refresh token (jamais o token cru), e a versão atual
--                  pra rotação.
-- otp_codes:       código SMS de 6 dígitos. TTL controlado por expires_at.
--                  Limpeza via job assíncrono (futuro worker).

CREATE TABLE user_devices (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  device_id       TEXT NOT NULL,
  device_name     TEXT,
  device_os       TEXT,
  last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (user_id, device_id)
);

CREATE INDEX user_devices_user_idx ON user_devices(user_id);

CREATE TABLE auth_sessions (
  id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id              UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  device_id            UUID NOT NULL REFERENCES user_devices(id) ON DELETE CASCADE,
  refresh_token_hash   TEXT NOT NULL,
  refresh_token_version INTEGER NOT NULL DEFAULT 1,
  ip_address           INET,
  user_agent           TEXT,
  expires_at           TIMESTAMPTZ NOT NULL,
  revoked_at           TIMESTAMPTZ,
  created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX auth_sessions_refresh_hash_uq ON auth_sessions(refresh_token_hash);
CREATE INDEX auth_sessions_user_idx ON auth_sessions(user_id) WHERE revoked_at IS NULL;
CREATE INDEX auth_sessions_device_idx ON auth_sessions(device_id);

CREATE TRIGGER auth_sessions_set_updated_at
  BEFORE UPDATE ON auth_sessions
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();

CREATE TABLE otp_codes (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  phone           VARCHAR(20) NOT NULL,
  code_hash       TEXT NOT NULL,
  purpose         TEXT NOT NULL CHECK (purpose IN ('login', 'register', 'phone_change')),
  attempts        INTEGER NOT NULL DEFAULT 0,
  consumed_at     TIMESTAMPTZ,
  expires_at      TIMESTAMPTZ NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX otp_codes_phone_active_idx
  ON otp_codes(phone, purpose)
  WHERE consumed_at IS NULL;
