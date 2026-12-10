-- A profile belongs to an account. Whoever signs in is one partner of the household; the other has no sign-in.
-- email is the sign-in name, stored lower-cased; no mail is ever sent to it. password_hash and recovery_hash are
-- bcrypt. session_epoch travels in the session cookie: raising it ends every session issued before.
-- AUTOINCREMENT: a deleted account's id is never given out again, or a cookie that outlived it would fit the next.
CREATE TABLE account (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    recovery_hash TEXT NOT NULL,
    session_epoch INTEGER NOT NULL DEFAULT 0,
    created_at    TEXT NOT NULL
);

-- The one profile of the time before accounts had no owner and is not handed to whoever registers first.
DROP TABLE profile;

-- The whole profile as one JSON document, one row per account. revision counts the saves: a save names the revision
-- it was made from, so a browser holding an older copy cannot overwrite what another one stored since.
CREATE TABLE profile (
    account_id INTEGER PRIMARY KEY REFERENCES account (id) ON DELETE CASCADE,
    doc        TEXT NOT NULL,
    revision   INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);
