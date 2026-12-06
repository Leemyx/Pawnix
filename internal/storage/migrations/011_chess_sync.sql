CREATE TABLE linked_chess_accounts (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL DEFAULT 1 CHECK (user_id = 1),
    platform TEXT NOT NULL CHECK (platform IN ('chesscom', 'lichess')),
    username TEXT NOT NULL CHECK (length(username) > 0 AND username = lower(trim(username))),
    last_synced_at INTEGER NOT NULL DEFAULT 0,
    since_ms INTEGER NOT NULL DEFAULT 0,
    last_archive_month TEXT NOT NULL DEFAULT '',
    sync_status TEXT NOT NULL DEFAULT 'idle' CHECK (sync_status IN ('idle', 'syncing', 'error')),
    last_error TEXT,
    UNIQUE (user_id, platform)
) STRICT;

CREATE TABLE external_chess_games (
    user_id INTEGER NOT NULL DEFAULT 1 CHECK (user_id = 1),
    platform TEXT NOT NULL CHECK (platform IN ('chesscom', 'lichess')),
    external_game_id TEXT NOT NULL CHECK (length(external_game_id) > 0),
    game_id INTEGER REFERENCES games(id) ON DELETE SET NULL,
    white_username TEXT NOT NULL,
    black_username TEXT NOT NULL,
    white_rating INTEGER NOT NULL,
    black_rating INTEGER NOT NULL,
    played_at INTEGER NOT NULL,
    external_url TEXT NOT NULL,
    PRIMARY KEY (user_id, platform, external_game_id)
) STRICT;

CREATE INDEX external_chess_games_library ON external_chess_games(game_id);
