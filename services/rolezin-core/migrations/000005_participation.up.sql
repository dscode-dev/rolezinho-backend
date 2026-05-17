-- Participação em eventos.
--
-- role:   participant | moderator | creator
-- state:  invited | interested | going | checked_in | declined | banned
--
-- Contador denormalizado em events.participants_count via trigger,
-- considerando apenas estados ativos (going/checked_in).

CREATE TABLE event_participants (
  event_id        UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role            TEXT NOT NULL DEFAULT 'participant'
                  CHECK (role IN ('participant', 'moderator', 'creator')),
  state           TEXT NOT NULL DEFAULT 'going'
                  CHECK (state IN ('invited', 'interested', 'going', 'checked_in', 'declined', 'banned')),
  invited_by      UUID REFERENCES users(id) ON DELETE SET NULL,
  joined_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (event_id, user_id)
);

CREATE INDEX event_participants_user_idx ON event_participants(user_id);
CREATE INDEX event_participants_state_idx ON event_participants(event_id, state);

CREATE TRIGGER event_participants_set_updated_at
  BEFORE UPDATE ON event_participants
  FOR EACH ROW
  EXECUTE FUNCTION set_updated_at();

-- Trigger: mantém events.participants_count consistente.
CREATE OR REPLACE FUNCTION bump_event_participants()
RETURNS TRIGGER AS $$
DECLARE
  was_active BOOLEAN;
  is_active  BOOLEAN;
BEGIN
  IF TG_OP = 'INSERT' THEN
    IF NEW.state IN ('going', 'checked_in') THEN
      UPDATE events SET participants_count = participants_count + 1 WHERE id = NEW.event_id;
    END IF;
    RETURN NEW;
  ELSIF TG_OP = 'UPDATE' THEN
    was_active := OLD.state IN ('going', 'checked_in');
    is_active  := NEW.state IN ('going', 'checked_in');
    IF was_active AND NOT is_active THEN
      UPDATE events SET participants_count = GREATEST(0, participants_count - 1) WHERE id = NEW.event_id;
    ELSIF NOT was_active AND is_active THEN
      UPDATE events SET participants_count = participants_count + 1 WHERE id = NEW.event_id;
    END IF;
    RETURN NEW;
  ELSIF TG_OP = 'DELETE' THEN
    IF OLD.state IN ('going', 'checked_in') THEN
      UPDATE events SET participants_count = GREATEST(0, participants_count - 1) WHERE id = OLD.event_id;
    END IF;
    RETURN OLD;
  END IF;
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER event_participants_bump
  AFTER INSERT OR UPDATE OF state OR DELETE ON event_participants
  FOR EACH ROW
  EXECUTE FUNCTION bump_event_participants();

-- Quando um event é criado, registra o criador como creator+going.
CREATE OR REPLACE FUNCTION ensure_creator_participation()
RETURNS TRIGGER AS $$
BEGIN
  INSERT INTO event_participants(event_id, user_id, role, state)
    VALUES (NEW.id, NEW.creator_id, 'creator', 'going')
    ON CONFLICT (event_id, user_id) DO NOTHING;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER events_ensure_creator_participation
  AFTER INSERT ON events
  FOR EACH ROW
  EXECUTE FUNCTION ensure_creator_participation();
