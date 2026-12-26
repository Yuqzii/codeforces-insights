-- NULL means the score is unknown, because the contestant was missing from the standings.
ALTER TABLE contest_results
ALTER COLUMN points DROP NOT NULL;
