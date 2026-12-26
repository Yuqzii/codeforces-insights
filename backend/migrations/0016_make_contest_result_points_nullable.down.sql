BEGIN;

UPDATE contest_results SET points = 0 WHERE points IS NULL;

ALTER TABLE contest_results
ALTER COLUMN points SET NOT NULL;

COMMIT;
