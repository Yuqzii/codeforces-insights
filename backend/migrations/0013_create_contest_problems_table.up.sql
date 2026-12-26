-- Only used for getting points for each problem on a contest.
-- Necessary because problemset.problems stored in the problems table only has one of each problem,
-- which might not be the correct points for all the contests it appears in.
CREATE TABLE IF NOT EXISTS contest_problems (
	contest_id INT NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
	index CHAR(2) NOT NULL,
	points REAL,
	PRIMARY KEY (contest_id, index)
);
