package game

import (
	"errors"
	"fmt"
	"math"
	"time"
)

const (
	minCutMs  = 5000
	slackMs   = 1000
	bellGrace = 2 * time.Second
	maxWPM    = 250
	minRoundS = 30
	maxRoundS = 900
)

var (
	ErrNoRound   = errors.New("no such round")
	ErrRoundOver = errors.New("round is over")
	ErrTooShort  = errors.New("run too short")
	ErrTooLong   = errors.New("run too long")
	ErrTooFast   = errors.New("run too fast")
	ErrBadInput  = errors.New("bad input")
)

type Settings struct {
	Lang         string `json:"lang"`
	Uppercase    bool   `json:"uppercase"`
	Numbers      bool   `json:"numbers"`
	Symbols      bool   `json:"symbols"`
	Backtrack    bool   `json:"backtrack"`
	Content      string `json:"content"`
	RoundSeconds int    `json:"roundSeconds"`
	RunMode      string `json:"runMode"`
	RunValue     int    `json:"runValue"`
}

func (s Settings) Validate() error {
	switch s.Content {
	case "words":
		if s.Lang != "fr" && s.Lang != "en" {
			return fmt.Errorf("invalid lang %q", s.Lang)
		}
	case "python":
	default:
		return fmt.Errorf("invalid content %q", s.Content)
	}
	if s.RoundSeconds < minRoundS || s.RoundSeconds > maxRoundS {
		return fmt.Errorf("roundSeconds must be %d..%d", minRoundS, maxRoundS)
	}
	var allowed []int
	switch s.RunMode {
	case "time":
		allowed = []int{10, 20, 30}
	case "words":
		allowed = []int{10, 25, 50}
	default:
		return fmt.Errorf("invalid runMode %q", s.RunMode)
	}
	for _, v := range allowed {
		if v == s.RunValue {
			return nil
		}
	}
	return fmt.Errorf("invalid runValue %d for mode %s", s.RunValue, s.RunMode)
}

type RunInput struct {
	RoundID      int64
	CorrectChars int
	TypedChars   int
	DurationMs   int64
	CutByBell    bool
}

type Score struct{ WPM, Accuracy float64 }

type RoundInfo struct {
	ID       int64
	Settings Settings
	EndsAt   time.Time
	Running  bool
}

// Round is a stored round; the API layer converts it to RoundState (unix ms).
type Round struct {
	ID        int64     `json:"id"`
	Number    int64     `json:"number"`
	Settings  Settings  `json:"settings"`
	StartedAt time.Time `json:"startedAt"`
	EndsAt    time.Time `json:"endsAt"`
	Status    string    `json:"status"`
}

// BestRun is a player's best run in a round (== TS Entry).
type BestRun struct {
	PlayerID int64     `json:"playerId"`
	Pseudo   string    `json:"pseudo"`
	WPM      float64   `json:"wpm"`
	Accuracy float64   `json:"accuracy"`
	At       time.Time `json:"-"`
}

func ValidateRun(in RunInput, r RoundInfo, now time.Time) (Score, error) {
	if in.TypedChars <= 0 || in.CorrectChars < 0 || in.CorrectChars > in.TypedChars || in.DurationMs <= 0 {
		return Score{}, ErrBadInput
	}
	if in.RoundID != r.ID {
		return Score{}, ErrNoRound
	}
	if !r.Running && now.After(r.EndsAt.Add(bellGrace)) {
		return Score{}, ErrRoundOver
	}
	if in.CutByBell && in.DurationMs < minCutMs {
		return Score{}, ErrTooShort
	}
	limit := int64(r.Settings.RoundSeconds) * 1000
	if r.Settings.RunMode == "time" {
		limit = int64(r.Settings.RunValue) * 1000
	}
	if in.DurationMs > limit+slackMs {
		return Score{}, ErrTooLong
	}
	wpm := float64(in.CorrectChars) / 5 / (float64(in.DurationMs) / 60000)
	if wpm > maxWPM {
		return Score{}, ErrTooFast
	}
	return Score{WPM: wpm, Accuracy: float64(in.CorrectChars) / float64(in.TypedChars)}, nil
}

type Ranked struct {
	WPM, Accuracy float64
	At            time.Time
}

// Less reports whether a ranks before b: rounded WPM, then accuracy, then earliest.
func Less(a, b Ranked) bool {
	if ra, rb := math.Round(a.WPM), math.Round(b.WPM); ra != rb {
		return ra > rb
	}
	if a.Accuracy != b.Accuracy {
		return a.Accuracy > b.Accuracy
	}
	return a.At.Before(b.At)
}
