DROP VIEW IF EXISTS stat_hour_mv;
DROP TABLE IF EXISTS stat_hour;
ALTER TABLE stat_event DROP COLUMN IF EXISTS event_time;
