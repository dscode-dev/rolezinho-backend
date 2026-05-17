-- Eventos (rolês).
--
-- visibility:  public | private | secret
--   private = só seguidores do criador podem ver
--   secret  = só convidados/participantes
-- status:      draft | scheduled | live | ended | cancelled
-- latitude/longitude: GUARDADOS COMO DOUBLE PRECISION. Pra busca por
--                     proximidade usamos ll_to_earth + cube (earthdistance).
--                     Migrar pra PostGIS quando o volume justificar.
--
-- categories: lookup table editável pelo admin via edge.

CREATE TABLE categories (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  slug        TEXT NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  icon        TEXT,
  color       TEXT,
  position    INTEGER NOT NULL DEFAULT 0,
  active      BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX categories_active_position_idx ON categories(active, position);

CREATE TABLE events (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  creator_id      UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  title           TEXT NOT NULL,
  description     TEXT,
  cover_url       TEXT,
  category_id     UUID REFERENCES categories(id) ON DELETE SET NULL,
  starts_at       TIMESTAMPTZ NOT NULL,
  ends_at         TIMESTAMPTZ,
  visibility      TEXT NOT NULL DEFAULT 'public'
                  CHECK (visibility IN ('public', 'private', 'secret')),
  status          TEXT NOT NULL DEFAULT 'scheduled'
                  CHECK (status IN ('draft', 'scheduled', 'live', 'ended', 'cancelled')),
  latitude        DOUBLE PRECISION NOT NULL,
  longitude       DOUBLE PRECISION NOT NULL,
  location_label  TEXT,
  max_attendees   INTEGER,
  participants_count INTEGER NOT NULL DEFAULT 0,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (ends_at IS NULL OR ends_at > starts_at)
);

CREATE INDEX events_creator_idx ON events(creator_id);
CREATE INDEX events_category_idx ON events(category_id);
CREATE INDEX events_starts_at_idx ON events(starts_at);
CREATE INDEX events_status_idx ON events(status);

-- Index espacial: ll_to_earth permite consultas de proximidade
--   WHERE earth_box(ll_to_earth($lat,$lng), $radius_m) @> ll_to_earth(latitude, longitude)
CREATE INDEX events_geo_idx ON events USING gist (ll_to_earth(latitude, longitude));

CREATE TRIGGER events_set_updated_at
  BEFORE UPDATE ON events
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();
