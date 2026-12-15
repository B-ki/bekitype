package store

import (
	"testing"
	"time"

	"keyrace/internal/game"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var st = game.Settings{Lang: "en", Content: "words", RoundSeconds: 180, RunMode: "time", RunValue: 30, Backtrack: true}

func TestPseudoCaseInsensitive(t *testing.T) {
	s := open(t)
	a, err := s.UpsertPlayer("Alice")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.UpsertPlayer("alice")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID || b.Pseudo != "Alice" {
		t.Fatalf("got %+v then %+v", a, b)
	}
}

func TestRoundNumbering(t *testing.T) {
	s := open(t)
	now := time.Now()
	for i := int64(1); i <= 2; i++ {
		r, err := s.CreateRound(st, now, now.Add(time.Minute))
		if err != nil || r.Number != i || r.Status != "running" {
			t.Fatalf("round %d: %+v %v", i, r, err)
		}
	}
	last, err := s.LastRound()
	if err != nil || last == nil || last.Number != 2 || last.Settings != st {
		t.Fatalf("last: %+v %v", last, err)
	}
	if err := s.SetRoundStatus(last.ID, "finished", now); err != nil {
		t.Fatal(err)
	}
	rs, _ := s.Rounds()
	if len(rs) != 2 || rs[1].Status != "finished" {
		t.Fatalf("rounds: %+v", rs)
	}
}

func TestLastRoundNone(t *testing.T) {
	if r, err := open(t).LastRound(); r != nil || err != nil {
		t.Fatalf("got %v %v", r, err)
	}
}

func TestBestRunsPerPlayerExcludesHidden(t *testing.T) {
	s := open(t)
	now := time.Now()
	r, _ := s.CreateRound(st, now, now.Add(time.Minute))
	alice, _ := s.UpsertPlayer("alice")
	bob, _ := s.UpsertPlayer("bob")
	in := game.RunInput{RoundID: r.ID, CorrectChars: 10, TypedChars: 10, DurationMs: 1000}
	for i, w := range []float64{90, 110} {
		if err := s.InsertRun(r.ID, alice.ID, game.Score{WPM: w, Accuracy: 1}, in, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	s.InsertRun(r.ID, bob.ID, game.Score{WPM: 150, Accuracy: 1}, in, now)
	if err := s.SetHidden(bob.ID, true); err != nil {
		t.Fatal(err)
	}
	got, err := s.BestRuns(r.ID)
	if err != nil || len(got) != 1 || got[0].Pseudo != "alice" || got[0].WPM != 110 {
		t.Fatalf("got %+v %v", got, err)
	}
	if p, err := s.PlayerByID(bob.ID); err != nil || !p.Hidden {
		t.Fatalf("%+v %v", p, err)
	}
	if _, err := s.PlayerByID(999); err == nil {
		t.Fatal("want error")
	}
}
