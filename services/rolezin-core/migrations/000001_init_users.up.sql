-- Tabela de usuários (entidade central).
--
-- handle:  case-insensitive, único, formato @user
-- status:  pending_verification | active | suspended | deleted
-- phone:   nullable porque OAuth/email login podem ser adicionados depois.
-- birth_date: validamos idade no app/server (no SQL não há check de idade).

CREATE TABLE users (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  handle          CITEXT NOT NULL UNIQUE,
  name            TEXT NOT NULL,
  avatar_url      TEXT,
  bio             TEXT,
  phone           VARCHAR(20),
  birth_date      DATE,
  status          TEXT NOT NULL DEFAULT 'pending_verification'
                  CHECK (status IN ('pending_verification', 'active', 'suspended', 'deleted')),
  password_hash   TEXT,
  email           CITEXT,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_phone_uq ON users(phone) WHERE phone IS NOT NULL;
CREATE UNIQUE INDEX users_email_uq ON users(email) WHERE email IS NOT NULL;
CREATE INDEX users_status_idx ON users(status);

-- Trigger pra manter updated_at consistente.
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_set_updated_at
  BEFORE UPDATE ON users
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();
