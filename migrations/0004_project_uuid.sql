-- Public project id. The integer id stays the internal primary key / foreign key target.
ALTER TABLE projects ADD COLUMN uuid TEXT;
UPDATE projects SET uuid = lower(hex(randomblob(4))) || '-' || lower(hex(randomblob(2))) || '-4' || substr(lower(hex(randomblob(2))), 2) || '-' || substr('89ab', abs(random()) % 4 + 1, 1) || substr(lower(hex(randomblob(2))), 2) || '-' || lower(hex(randomblob(6))) WHERE uuid IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_projects_uuid ON projects(uuid);
