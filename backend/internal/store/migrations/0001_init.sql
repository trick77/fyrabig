-- One installation plans one household: a single row, the whole profile as one JSON document.
-- revision counts the saves: a save names the revision it was made from, so a browser holding an older copy cannot
-- overwrite what another one stored since.
CREATE TABLE profile (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    doc        TEXT NOT NULL,
    revision   INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);
