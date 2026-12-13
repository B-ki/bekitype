package game_test

import (
	"errors"
	"testing"
	"time"

	"keyrace/internal/game"
	"keyrace/internal/store"
)

var st = game.Settings{Lang: "en", Content: "words", RoundSeconds: 180, RunMode: "time", RunValue: 30}

type env struct {
	g      *game.Game
	s      *store.Store
	clock  time.Time
	events []game.Event
}

func newEnv(t *testing.T) *env {
	t.Helper()
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{s: s, clock: time.UnixMilli(1_000_000)}
	e.g = game.New(s, func() time.Time { return e.clock }, func(ev game.Event) { e.events = append(e.events, ev) })
	t.Cleanup(func() { e.g.Stop() })
	return e
}

func (e *env) player(t *testing.T, pseudo string) int64 {
	t.Helper()
	p, err := e.s.UpsertPlayer(pseudo)
	if err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func TestStartWhileRunningFails(t *testing.T) {
	e := newEnv(t)
	if _, err := e.g.Start(st); err != nil {
		t.Fatal(err)
	}
	if _, err := e.g.Start(st); !errors.Is(err, game.ErrRoundRunning) {
		t.Fatalf("want ErrRoundRunning, got %v", err)
	}
	bad := st
	bad.RoundSeconds = 1
	if _, err := newEnv(t).g.Start(bad); err == nil {
		t.Fatal("invalid settings accepted")
	}
}

func TestStopFinishesRound(t *testing.T) {
	e := newEnv(t)
	if _, err := e.g.Stop(); !errors.Is(err, game.ErrNoRunningRound) {
		t.Fatalf("want ErrNoRunningRound, got %v", err)
	}
	r, _ := e.g.Start(st)
	e.clock = e.clock.Add(10 * time.Second)
	got, err := e.g.Stop()
	if err != nil || got.ID != r.ID || got.Status != "finished" || !got.EndsAt.Equal(e.clock) {
		t.Fatalf("bad stop: %+v %v", got, err)
	}
	if c := e.g.Current(); c == nil || c.Status != "finished" {
		t.Fatalf("current: %+v", c)
	}
	last := e.events[len(e.events)-1]
	if last.Kind != "round" || last.RoundID != r.ID {
		t.Fatalf("event: %+v", last)
	}
}

func TestSubmitRunAfterFinishCutByBell(t *testing.T) {
	e := newEnv(t)
	pid := e.player(t, "ann")
	if _, err := e.g.SubmitRun(pid, game.RunInput{RoundID: 1, CorrectChars: 50, TypedChars: 50, DurationMs: 6000}); !errors.Is(err, game.ErrNoRound) {
		t.Fatalf("want ErrNoRound, got %v", err)
	}
	r, _ := e.g.Start(st)
	e.g.Stop()
	e.clock = e.clock.Add(time.Second)
	in := game.RunInput{RoundID: r.ID, CorrectChars: 50, TypedChars: 50, DurationMs: 6000}
	if _, err := e.g.SubmitRun(pid, in); !errors.Is(err, game.ErrRoundOver) {
		t.Fatalf("non-cut: want ErrRoundOver, got %v", err)
	}
	in.CutByBell = true
	sc, err := e.g.SubmitRun(pid, in)
	if err != nil || sc.WPM != 100 {
		t.Fatalf("cut run: %+v %v", sc, err)
	}
	if e.events[len(e.events)-1].Kind != "leaderboard" {
		t.Fatalf("events: %+v", e.events)
	}
	lb, _ := e.g.Leaderboard(r.ID)
	if len(lb) != 1 || lb[0].Pseudo != "ann" {
		t.Fatalf("lb: %+v", lb)
	}
}

func TestLeaderboardSorted(t *testing.T) {
	e := newEnv(t)
	a, b := e.player(t, "a"), e.player(t, "b")
	r, _ := e.g.Start(st)
	if _, err := e.g.SubmitRun(a, game.RunInput{RoundID: r.ID, CorrectChars: 50, TypedChars: 50, DurationMs: 10000}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.g.SubmitRun(b, game.RunInput{RoundID: r.ID, CorrectChars: 100, TypedChars: 100, DurationMs: 10000}); err != nil {
		t.Fatal(err)
	}
	lb, _ := e.g.Leaderboard(r.ID)
	if len(lb) != 2 || lb[0].Pseudo != "b" {
		t.Fatalf("lb: %+v", lb)
	}
}

func TestHiddenPlayerExcludedThenRestored(t *testing.T) {
	e := newEnv(t)
	pid := e.player(t, "ann")
	r, _ := e.g.Start(st)
	e.g.SubmitRun(pid, game.RunInput{RoundID: r.ID, CorrectChars: 50, TypedChars: 50, DurationMs: 10000})
	n := len(e.events)
	if err := e.g.SetHidden(pid, true); err != nil {
		t.Fatal(err)
	}
	if lb, _ := e.g.Leaderboard(r.ID); len(lb) != 0 {
		t.Fatalf("hidden still listed: %+v", lb)
	}
	if len(e.events) != n+1 || e.events[n].Kind != "leaderboard" || e.events[n].RoundID != r.ID {
		t.Fatalf("events: %+v", e.events)
	}
	e.g.SetHidden(pid, false)
	if lb, _ := e.g.Leaderboard(r.ID); len(lb) != 1 {
		t.Fatalf("not restored: %+v", lb)
	}
}

func TestRestartRecoversRunningRound(t *testing.T) {
	e := newEnv(t)
	past, _ := e.s.CreateRound(st, e.clock.Add(-time.Minute), e.clock.Add(-time.Second))
	g := game.New(e.s, func() time.Time { return e.clock }, nil)
	defer g.Stop()
	if c := g.Current(); c == nil || c.ID != past.ID || c.Status != "finished" {
		t.Fatalf("current: %+v", c)
	}
	if l, _ := e.s.LastRound(); l.Status != "finished" {
		t.Fatalf("db status: %s", l.Status)
	}
}

func TestRestartRearmsTimer(t *testing.T) {
	e := newEnv(t)
	e.s.CreateRound(st, time.Now(), time.Now().Add(50*time.Millisecond))
	done := make(chan struct{})
	g := game.New(e.s, func() time.Time { return time.Now() }, func(ev game.Event) {
		if ev.Kind == "round" {
			close(done)
		}
	})
	defer g.Stop()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timer did not fire")
	}
	if c := g.Current(); c.Status != "finished" {
		t.Fatalf("status %s", c.Status)
	}
}

func TestSubmitRunPastEndsAtWithoutTimer(t *testing.T) {
	e := newEnv(t)
	pid := e.player(t, "ann")
	r, _ := e.g.Start(st)
	in := game.RunInput{RoundID: r.ID, CorrectChars: 50, TypedChars: 50, DurationMs: 6000}
	e.clock = r.EndsAt.Add(time.Second)
	if _, err := e.g.SubmitRun(pid, in); !errors.Is(err, game.ErrRoundOver) {
		t.Fatalf("non-cut: want ErrRoundOver, got %v", err)
	}
	in.CutByBell = true
	if _, err := e.g.SubmitRun(pid, in); err != nil {
		t.Fatalf("cut within grace: %v", err)
	}
	e.clock = r.EndsAt.Add(3 * time.Second)
	if _, err := e.g.SubmitRun(pid, in); !errors.Is(err, game.ErrRoundOver) {
		t.Fatalf("cut after grace: want ErrRoundOver, got %v", err)
	}
}

func TestStaleTimerCannotFinishNewerRound(t *testing.T) {
	e := newEnv(t)
	r1, _ := e.g.Start(st)
	e.g.Stop()
	r2, _ := e.g.Start(st)
	e.g.AutoFinish(r1.ID)
	if c := e.g.Current(); c.ID != r2.ID || c.Status != "running" {
		t.Fatalf("stale callback finished newer round: %+v", c)
	}
}

func TestStopEndsAtNotAfterPlannedEnd(t *testing.T) {
	e := newEnv(t)
	r, _ := e.g.Start(st)
	e.clock = r.EndsAt.Add(time.Minute)
	got, _ := e.g.Stop()
	if !got.EndsAt.Equal(r.EndsAt) {
		t.Fatalf("EndsAt %v, want %v", got.EndsAt, r.EndsAt)
	}
}
