-- Grafo social — owned pelo rolezin-core (Go).
--
-- Modelo simples: follower_id segue following_id. Sem aceite por enquanto
-- (em V2: contas privadas exigem follow_request).
--
-- Contadores são denormalizados em users_counters pra evitar count(*) caro
-- em listagens. Triggers mantêm consistência.

CREATE TABLE followers (
  follower_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  following_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (follower_id, following_id),
  CHECK (follower_id <> following_id)
);

CREATE INDEX followers_following_idx ON followers(following_id);
CREATE INDEX followers_follower_idx ON followers(follower_id);

CREATE TABLE user_counters (
  user_id           UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  followers_count   INTEGER NOT NULL DEFAULT 0,
  following_count   INTEGER NOT NULL DEFAULT 0,
  events_created    INTEGER NOT NULL DEFAULT 0,
  events_joined     INTEGER NOT NULL DEFAULT 0
);

-- Triggers de contadores.
CREATE OR REPLACE FUNCTION bump_follower_counters()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    INSERT INTO user_counters(user_id, followers_count)
      VALUES (NEW.following_id, 1)
      ON CONFLICT (user_id) DO UPDATE SET followers_count = user_counters.followers_count + 1;
    INSERT INTO user_counters(user_id, following_count)
      VALUES (NEW.follower_id, 1)
      ON CONFLICT (user_id) DO UPDATE SET following_count = user_counters.following_count + 1;
    RETURN NEW;
  ELSIF TG_OP = 'DELETE' THEN
    UPDATE user_counters SET followers_count = GREATEST(0, followers_count - 1)
      WHERE user_id = OLD.following_id;
    UPDATE user_counters SET following_count = GREATEST(0, following_count - 1)
      WHERE user_id = OLD.follower_id;
    RETURN OLD;
  END IF;
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER followers_bump_counters
  AFTER INSERT OR DELETE ON followers
  FOR EACH ROW
  EXECUTE FUNCTION bump_follower_counters();

-- Cria linha de counter pra novos users automaticamente.
CREATE OR REPLACE FUNCTION init_user_counters()
RETURNS TRIGGER AS $$
BEGIN
  INSERT INTO user_counters(user_id) VALUES (NEW.id)
    ON CONFLICT DO NOTHING;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_init_counters
  AFTER INSERT ON users
  FOR EACH ROW
  EXECUTE FUNCTION init_user_counters();
