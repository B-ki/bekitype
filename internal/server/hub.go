package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"keyrace/internal/game"
)

const (
	lbInterval = 500 * time.Millisecond
	clientBuf  = 32
)

type client struct{ send chan []byte }

type lbState struct {
	last    time.Time
	pending bool
}

type Hub struct {
	mu      sync.Mutex
	clients map[*client]struct{}
	lb      map[int64]*lbState

	g       atomic.Pointer[game.Game]
	initial func() []any // messages sent to a fresh client
}

func NewHub() *Hub {
	return &Hub{clients: map[*client]struct{}{}, lb: map[int64]*lbState{}}
}

// Broadcast never blocks: a client whose buffer is full is dropped.
func (h *Hub) Broadcast(msg any) {
	b, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c.send <- b:
		default:
			delete(h.clients, c)
			close(c.send)
		}
	}
}

// OnEvent is the game.New onChange callback.
func (h *Hub) OnEvent(e game.Event) {
	if h.g.Load() == nil {
		return
	}
	if e.Kind == "round" {
		h.sendRound()
		return
	}
	h.mu.Lock()
	st := h.lb[e.RoundID]
	if st == nil {
		st = &lbState{}
		h.lb[e.RoundID] = st
	}
	wait := lbInterval - time.Since(st.last)
	if wait <= 0 {
		st.last = time.Now()
		h.mu.Unlock()
		h.sendLeaderboard(e.RoundID)
		return
	}
	if !st.pending {
		st.pending = true
		time.AfterFunc(wait, func() {
			h.mu.Lock()
			st.pending, st.last = false, time.Now()
			h.mu.Unlock()
			h.sendLeaderboard(e.RoundID)
		})
	}
	h.mu.Unlock()
}

func (h *Hub) sendRound() {
	h.Broadcast(map[string]any{"type": "round", "round": toState(h.g.Load().Current(), time.Now())})
}

func (h *Hub) sendLeaderboard(id int64) {
	if m := h.leaderboardMsg(id); m != nil {
		h.Broadcast(m)
	}
}

func (h *Hub) leaderboardMsg(id int64) any {
	es, err := h.g.Load().Leaderboard(id)
	if err != nil {
		return nil
	}
	if es == nil {
		es = []game.BestRun{}
	}
	return map[string]any{"type": "leaderboard", "roundId": id, "entries": es}
}

func (h *Hub) Handle(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	c := &client{send: make(chan []byte, clientBuf)}
	// Welcome + register in one critical section: no broadcast can slip between them.
	h.mu.Lock()
	if h.initial != nil {
		for _, m := range h.initial() {
			if b, err := json.Marshal(m); err == nil {
				select {
				case c.send <- b:
				default: // buffer sized above the welcome count; never block under h.mu
				}
			}
		}
	}
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		if _, ok := h.clients[c]; ok {
			delete(h.clients, c)
			close(c.send)
		}
		h.mu.Unlock()
	}()

	ctx := conn.CloseRead(r.Context())
	for {
		select {
		case b, ok := <-c.send:
			if !ok {
				conn.Close(websocket.StatusPolicyViolation, "too slow")
				return
			}
			wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Write(wctx, websocket.MessageText, b)
			cancel()
			if err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}
