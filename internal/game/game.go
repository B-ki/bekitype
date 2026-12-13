package game

import (
	"errors"
	"log"
	"sort"
	"sync"
	"time"
)

var (
	ErrRoundRunning   = errors.New("a round is already running")
	ErrNoRunningRound = errors.New("no running round")
)

// Repo is the persistence the Game needs; *store.Store satisfies it.
type Repo interface {
	CreateRound(st Settings, startedAt, endsAt time.Time) (Round, error)
	SetRoundStatus(id int64, status string, endsAt time.Time) error
	LastRound() (*Round, error)
	InsertRun(roundID, playerID int64, sc Score, in RunInput, at time.Time) error
	BestRuns(roundID int64) ([]BestRun, error)
	SetHidden(id int64, hidden bool) error
}

// Event tells the transport layer what to broadcast. Kind is "round" or "leaderboard".
type Event struct {
	Kind    string
	RoundID int64
}

type Game struct {
	repo     Repo
	now      func() time.Time
	onChange func(Event)

	mu    sync.Mutex
	cur   *Round
	timer *time.Timer
}

func New(repo Repo, now func() time.Time, onChange func(Event)) *Game {
	if onChange == nil {
		onChange = func(Event) {}
	}
	g := &Game{repo: repo, now: now, onChange: onChange}
	// Startup recovery: errors leave g.cur nil, same as an empty DB.
	r, err := repo.LastRound()
	if err != nil || r == nil {
		return g
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cur = r
	if r.Status == "running" {
		if d := r.EndsAt.Sub(now()); d > 0 {
			g.arm(r.ID, d)
		} else if err := repo.SetRoundStatus(r.ID, "finished", r.EndsAt); err != nil {
			log.Printf("game: recover round %d: %v", r.ID, err)
		} else {
			r.Status = "finished"
		}
	}
	return g
}

// arm must be called with g.mu held.
func (g *Game) arm(id int64, d time.Duration) {
	g.timer = time.AfterFunc(d, func() { g.autoFinish(id) })
}

func (g *Game) autoFinish(id int64) {
	g.mu.Lock()
	if g.cur == nil || g.cur.ID != id || g.cur.Status != "running" {
		g.mu.Unlock()
		return
	}
	err := g.finishLocked(g.cur.EndsAt)
	g.mu.Unlock()
	if err != nil {
		log.Printf("game: auto-finish round %d: %v", id, err)
		return
	}
	g.onChange(Event{"round", id})
}

// finishLocked persists "finished" then updates the in-memory round.
func (g *Game) finishLocked(endsAt time.Time) error {
	if err := g.repo.SetRoundStatus(g.cur.ID, "finished", endsAt); err != nil {
		return err
	}
	g.cur.Status, g.cur.EndsAt = "finished", endsAt
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
	return nil
}

func (g *Game) Start(st Settings) (Round, error) {
	if err := st.Validate(); err != nil {
		return Round{}, err
	}
	g.mu.Lock()
	if g.cur != nil && g.cur.Status == "running" {
		g.mu.Unlock()
		return Round{}, ErrRoundRunning
	}
	start := g.now()
	endsAt := start.Add(time.Duration(st.RoundSeconds) * time.Second)
	r, err := g.repo.CreateRound(st, start, endsAt)
	if err != nil {
		g.mu.Unlock()
		return Round{}, err
	}
	g.cur = &r
	g.arm(r.ID, endsAt.Sub(g.now()))
	g.mu.Unlock()
	g.onChange(Event{"round", r.ID})
	return r, nil
}

func (g *Game) Stop() (Round, error) {
	g.mu.Lock()
	if g.cur == nil || g.cur.Status != "running" {
		g.mu.Unlock()
		return Round{}, ErrNoRunningRound
	}
	end := g.now()
	if g.cur.EndsAt.Before(end) {
		end = g.cur.EndsAt
	}
	if err := g.finishLocked(end); err != nil {
		g.mu.Unlock()
		return Round{}, err
	}
	r := *g.cur
	g.mu.Unlock()
	g.onChange(Event{"round", r.ID})
	return r, nil
}

// Current returns a copy of the latest round, or nil if none exists.
func (g *Game) Current() *Round {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cur == nil {
		return nil
	}
	r := *g.cur
	return &r
}

func (g *Game) SubmitRun(playerID int64, in RunInput) (Score, error) {
	g.mu.Lock()
	if g.cur == nil {
		g.mu.Unlock()
		return Score{}, ErrNoRound
	}
	now := g.now()
	// Time check too: the timer may not have fired yet, or may have failed to persist.
	info := RoundInfo{ID: g.cur.ID, Settings: g.cur.Settings, EndsAt: g.cur.EndsAt,
		Running: g.cur.Status == "running" && now.Before(g.cur.EndsAt)}
	g.mu.Unlock()
	sc, err := ValidateRun(in, info, now)
	if err != nil {
		return Score{}, err
	}
	if err := g.repo.InsertRun(info.ID, playerID, sc, in, now); err != nil {
		return Score{}, err
	}
	g.onChange(Event{"leaderboard", info.ID})
	return sc, nil
}

func (g *Game) Leaderboard(roundID int64) ([]BestRun, error) {
	out, err := g.repo.BestRuns(roundID)
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		return Less(Ranked{out[i].WPM, out[i].Accuracy, out[i].At}, Ranked{out[j].WPM, out[j].Accuracy, out[j].At})
	})
	return out, nil
}

func (g *Game) SetHidden(playerID int64, hidden bool) error {
	if err := g.repo.SetHidden(playerID, hidden); err != nil {
		return err
	}
	if r := g.Current(); r != nil {
		g.onChange(Event{"leaderboard", r.ID})
	}
	return nil
}
