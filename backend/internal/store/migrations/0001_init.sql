-- One installation plans one household: a single row, the whole profile as one JSON document.
CREATE TABLE profile (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    doc        TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
