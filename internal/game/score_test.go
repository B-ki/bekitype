package game

import (
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func settings(mode string, v int) Settings {
	return Settings{Lang: "en", Content: "words", RoundSeconds: 180, RunMode: mode, RunValue: v}
}

func TestValidateRun(t *testing.T) {
	end := t0.Add(180 * time.Second)
	run := func(s Settings, running bool) RoundInfo {
		return RoundInfo{ID: 7, Settings: s, EndsAt: end, Running: running}
	}
	tm, wd := settings("time", 30), settings("words", 25)
	in := func(c, ty int, ms int64, cut bool) RunInput {
		return RunInput{RoundID: 7, CorrectChars: c, TypedChars: ty, DurationMs: ms, CutByBell: cut}
	}
	bad := in(10, 10, 5000, false)
	bad.RoundID = 8

	cases := []struct {
		name string
		in   RunInput
		r    RoundInfo
		now  time.Time
		want error
		wpm  float64
	}{
		{"ok", in(250, 260, 30000, false), run(tm, true), t0, nil, 100},
		{"time limit exact+1s", in(250, 260, 31000, false), run(tm, true), t0, nil, 0},
		{"time too long", in(250, 260, 31001, false), run(tm, true), t0, ErrTooLong, 0},
		{"words ok", in(100, 100, 120000, false), run(wd, true), t0, nil, 0},
		{"words too long", in(100, 100, 181001, false), run(wd, true), t0, ErrTooLong, 0},
		{"wpm 250", in(625, 625, 30000, false), run(tm, true), t0, nil, 250},
		{"wpm 252", in(630, 630, 30000, false), run(tm, true), t0, ErrTooFast, 0},
		{"bell grace ok", in(50, 50, 5000, true), run(tm, false), end.Add(1500 * time.Millisecond), nil, 0},
		{"bell grace over", in(50, 50, 5000, true), run(tm, false), end.Add(2500 * time.Millisecond), ErrRoundOver, 0},
		{"non-cut grace ok", in(50, 50, 5000, false), run(tm, false), end.Add(1500 * time.Millisecond), nil, 0},
		{"non-cut grace over", in(50, 50, 5000, false), run(tm, false), end.Add(2500 * time.Millisecond), ErrRoundOver, 0},
		{"bell too short", in(50, 50, 4999, true), run(tm, false), end, ErrTooShort, 0},
		{"typed 0", in(0, 0, 5000, false), run(tm, true), t0, ErrBadInput, 0},
		{"correct > typed", in(11, 10, 5000, false), run(tm, true), t0, ErrBadInput, 0},
		{"duration 0", in(10, 10, 0, false), run(tm, true), t0, ErrBadInput, 0},
		{"round mismatch", bad, run(tm, true), t0, ErrNoRound, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := ValidateRun(c.in, c.r, c.now)
			if !errors.Is(err, c.want) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
			if c.wpm != 0 && (s.WPM != c.wpm) {
				t.Fatalf("wpm = %v, want %v", s.WPM, c.wpm)
			}
		})
	}
	s, _ := ValidateRun(in(250, 260, 30000, false), run(tm, true), t0)
	if s.Accuracy != 250.0/260 {
		t.Fatalf("accuracy = %v", s.Accuracy)
	}
}

func TestLess(t *testing.T) {
	a := Ranked{WPM: 100.4, Accuracy: 0.90, At: t0}
	b := Ranked{WPM: 100.2, Accuracy: 0.95, At: t0}
	if !Less(b, a) || Less(a, b) {
		t.Error("same rounded wpm: accuracy should win")
	}
	if !Less(Ranked{WPM: 101}, Ranked{WPM: 100}) {
		t.Error("higher wpm should win")
	}
	e, l := Ranked{WPM: 100, Accuracy: 1, At: t0}, Ranked{WPM: 100, Accuracy: 1, At: t0.Add(time.Second)}
	if !Less(e, l) || Less(l, e) {
		t.Error("tie: earlier run should win")
	}
}

func TestSettingsValidate(t *testing.T) {
	ok := settings("time", 30)
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	mut := func(f func(*Settings)) error { s := ok; f(&s); return s.Validate() }
	if mut(func(s *Settings) { s.RunValue = 15 }) == nil {
		t.Error("runValue 15 in time mode should fail")
	}
	if mut(func(s *Settings) { s.RunMode, s.RunValue = "words", 50 }) != nil {
		t.Error("words 50 should pass")
	}
	if mut(func(s *Settings) { s.RunMode, s.RunValue = "words", 30 }) == nil {
		t.Error("words 30 should fail")
	}
	if mut(func(s *Settings) { s.Content, s.Lang = "python", "" }) != nil {
		t.Error("python with empty lang should pass")
	}
	if mut(func(s *Settings) { s.Lang = "" }) == nil {
		t.Error("words with empty lang should fail")
	}
	if mut(func(s *Settings) { s.RoundSeconds = 20 }) == nil {
		t.Error("roundSeconds 20 should fail")
	}
	if mut(func(s *Settings) { s.RoundSeconds = 900 }) != nil {
		t.Error("roundSeconds 900 should pass")
	}
	if mut(func(s *Settings) { s.RunMode = "x" }) == nil {
		t.Error("bad runMode should fail")
	}
	if mut(func(s *Settings) { s.Content = "x" }) == nil {
		t.Error("bad content should fail")
	}
}
