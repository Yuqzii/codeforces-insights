ALTER TABLE contests
ADD COLUMN type TEXT CHECK(type IN ('CF', 'IOI', 'ICPC'));
