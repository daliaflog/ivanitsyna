ALTER TABLE events ADD COLUMN IF NOT EXISTS queued boolean NOT NULL DEFAULT false;
CREATE OR REPLACE FUNCTION reset_queue() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF (NEW.starts,NEW.reminder_ns) IS DISTINCT FROM (OLD.starts,OLD.reminder_ns) THEN
  NEW.queued := false;
 END IF;
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS reset_queue_on_change ON events;
CREATE TRIGGER reset_queue_on_change BEFORE UPDATE ON events FOR EACH ROW EXECUTE FUNCTION reset_queue();
