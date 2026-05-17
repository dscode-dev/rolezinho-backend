DROP TRIGGER IF EXISTS events_ensure_creator_participation ON events;
DROP FUNCTION IF EXISTS ensure_creator_participation();
DROP TRIGGER IF EXISTS event_participants_bump ON event_participants;
DROP FUNCTION IF EXISTS bump_event_participants();
DROP TRIGGER IF EXISTS event_participants_set_updated_at ON event_participants;
DROP TABLE IF EXISTS event_participants;
