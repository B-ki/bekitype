// Package store persists players, rounds and runs in SQLite. Times are unix ms.
package store

import (
	"database/sql"
	"encoding/json"
	"time"

	"keyrace/internal/game"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

type Player struct {
	ID     int64
	Pseudo string
	Hidden bool
}

const schema = `
CREATE TABLE IF NOT EXISTS players (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  pseudo TEXT NOT NULL UNIQUE COLLATE NOCASE,
  hidden INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS rounds (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  number INTEGER NOT NULL,
  settings_json TEXT NOT NULL,
  duration_s INTEGER NOT NULL,
  started_at INTEGER NOT NULL,
  ends_at INTEGER NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('running','finished'))
);
CREATE TABLE IF NOT EXISTS runs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  round_id INTEGER NOT NULL REFERENCES rounds(id),
  player_id INTEGER NOT NULL REFERENCES players(id),
  wpm REAL NOT NULL,
  accuracy REAL NOT NULL,
  duration_ms INTEGER NOT NULL,
  correct_chars INTEGER NOT NULL,
  typed_chars INTEGER NOT NULL,
  cut_by_bell INTEGER NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS runs_round ON runs(round_id);`

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// One connection: required for :memory:, and serializes writes.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) UpsertPlayer(pseudo string) (Player, error) {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO players(pseudo, created_at) VALUES(?, ?)`,
		pseudo, time.Now().UnixMilli())
	if err != nil {
		return Player{}, err
	}
	return s.scanPlayer(s.db.QueryRow(`SELECT id, pseudo, hidden FROM players WHERE pseudo = ?`, pseudo))
}

func (s *Store) scanPlayer(r *sql.Row) (Player, error) {
	var p Player
	err := r.Scan(&p.ID, &p.Pseudo, &p.Hidden)
	return p, err
}

func (s *Store) PlayerByID(id int64) (Player, error) {
	return s.scanPlayer(s.db.QueryRow(`SELECT id, pseudo, hidden FROM players WHERE id = ?`, id))
}

func (s *Store) Players() ([]Player, error) {
	rows, err := s.db.Query(`SELECT id, pseudo, hidden FROM players ORDER BY pseudo`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Player
	for rows.Next() {
		var p Player
		if err := rows.Scan(&p.ID, &p.Pseudo, &p.Hidden); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) SetHidden(id int64, hidden bool) error {
	_, err := s.db.Exec(`UPDATE players SET hidden = ? WHERE id = ?`, hidden, id)
	return err
}

func (s *Store) CreateRound(st game.Settings, startedAt, endsAt time.Time) (game.Round, error) {
	b, err := json.Marshal(st)
	if err != nil {
		return game.Round{}, err
	}
	res, err := s.db.Exec(`INSERT INTO rounds(number, settings_json, duration_s, started_at, ends_at, status)
		VALUES((SELECT COALESCE(MAX(number), 0) + 1 FROM rounds), ?, ?, ?, ?, 'running')`,
		string(b), st.RoundSeconds, startedAt.UnixMilli(), endsAt.UnixMilli())
	if err != nil {
		return game.Round{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return game.Round{}, err
	}
	return s.roundByID(id)
}

func (s *Store) SetRoundStatus(id int64, status string, endsAt time.Time) error {
	_, err := s.db.Exec(`UPDATE rounds SET status = ?, ends_at = ? WHERE id = ?`,
		status, endsAt.UnixMilli(), id)
	return err
}

const roundCols = `id, number, settings_json, started_at, ends_at, status`

type scanner interface{ Scan(...any) error }

func scanRound(r scanner) (game.Round, error) {
	var rd game.Round
	var js string
	var started, ends int64
	if err := r.Scan(&rd.ID, &rd.Number, &js, &started, &ends, &rd.Status); err != nil {
		return rd, err
	}
	rd.StartedAt, rd.EndsAt = time.UnixMilli(started), time.UnixMilli(ends)
	return rd, json.Unmarshal([]byte(js), &rd.Settings)
}

func (s *Store) roundByID(id int64) (game.Round, error) {
	return scanRound(s.db.QueryRow(`SELECT `+roundCols+` FROM rounds WHERE id = ?`, id))
}

func (s *Store) Rounds() ([]game.Round, error) {
	rows, err := s.db.Query(`SELECT ` + roundCols + ` FROM rounds ORDER BY number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []game.Round
	for rows.Next() {
		rd, err := scanRound(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rd)
	}
	return out, rows.Err()
}

// LastRound returns nil when no round exists.
func (s *Store) LastRound() (*game.Round, error) {
	rd, err := scanRound(s.db.QueryRow(`SELECT ` + roundCols + ` FROM rounds ORDER BY number DESC LIMIT 1`))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rd, nil
}

func (s *Store) InsertRun(roundID, playerID int64, sc game.Score, in game.RunInput, at time.Time) error {
	_, err := s.db.Exec(`INSERT INTO runs(round_id, player_id, wpm, accuracy, duration_ms,
		correct_chars, typed_chars, cut_by_bell, created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		roundID, playerID, sc.WPM, sc.Accuracy, in.DurationMs, in.CorrectChars, in.TypedChars,
		in.CutByBell, at.UnixMilli())
	return err
}

// BestRuns returns one best run per non-hidden player, in no particular order.
func (s *Store) BestRuns(roundID int64) ([]game.BestRun, error) {
	rows, err := s.db.Query(`SELECT p.id, p.pseudo, r.wpm, r.accuracy, r.created_at
		FROM runs r JOIN players p ON p.id = r.player_id
		WHERE r.round_id = ? AND p.hidden = 0`, roundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	best := map[int64]game.BestRun{}
	for rows.Next() {
		var b game.BestRun
		var at int64
		if err := rows.Scan(&b.PlayerID, &b.Pseudo, &b.WPM, &b.Accuracy, &at); err != nil {
			return nil, err
		}
		b.At = time.UnixMilli(at)
		cur, ok := best[b.PlayerID]
		if !ok || game.Less(game.Ranked{WPM: b.WPM, Accuracy: b.Accuracy, At: b.At},
			game.Ranked{WPM: cur.WPM, Accuracy: cur.Accuracy, At: cur.At}) {
			best[b.PlayerID] = b
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]game.BestRun, 0, len(best))
	for _, b := range best {
		out = append(out, b)
	}
	return out, nil
}
