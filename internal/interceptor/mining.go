// Package interceptor implements the Log Interceptor & Evolution Engine
// (E05): trace aggregation, deterministic n-gram pattern mining, parameter
// extraction, artifact synthesis with risk scoring and candidate publishing.
package interceptor

import (
	"strings"
	"sync"
	"time"
)

// Call is one tool invocation from a trace event.
type Call struct {
	Tool      string
	Args      map[string]any
	LatencyMs int64
}

// Session is an aggregated sequence of calls sharing a session_id.
type Session struct {
	ID    string
	Calls []Call
}

// ExtractNgrams returns all contiguous n-grams of tool names.
func ExtractNgrams(tools []string, n int) [][]string {
	if len(tools) < n {
		return nil
	}
	out := make([][]string, 0, len(tools)-n+1)
	for i := 0; i+n <= len(tools); i++ {
		gram := make([]string, n)
		copy(gram, tools[i:i+n])
		out = append(out, gram)
	}
	return out
}

// ReadyPattern is a pattern whose occurrence count crossed the threshold.
type ReadyPattern struct {
	Tools       []string
	Occurrences int
	Sessions    []string
	// ArgSamples[i] holds the observed argument maps for step i.
	ArgSamples [][]map[string]any
	// AvgLatencyMs is the mean total latency of one pattern execution,
	// used as the cost signal in risk scoring (TRS §4.3).
	AvgLatencyMs int64
}

type patternState struct {
	occurrences    int
	sessions       []string
	argSamples     [][]map[string]any
	totalLatencyMs int64
	emitted        bool
}

// Accumulator counts pattern occurrences across sessions (E05-F02-T02)
// and applies feedback boosts (E05-F07).
type Accumulator struct {
	n         int
	threshold int

	mu       sync.Mutex
	patterns map[string]*patternState
	boosts   map[string]int
}

// NewAccumulator creates an accumulator for n-grams with an emission
// threshold (default per epic: n=3, threshold=5).
func NewAccumulator(n, threshold int) *Accumulator {
	return &Accumulator{
		n:         n,
		threshold: threshold,
		patterns:  map[string]*patternState{},
		boosts:    map[string]int{},
	}
}

// Boost raises the weight of a tool selected by agents (projection
// feedback): patterns containing boosted tools trigger earlier.
func (a *Accumulator) Boost(tool string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.boosts[tool]++
}

// Add ingests a completed session and returns any patterns that just
// crossed their threshold.
func (a *Accumulator) Add(s Session) []ReadyPattern {
	tools := make([]string, len(s.Calls))
	for i, c := range s.Calls {
		tools[i] = c.Tool
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	var ready []ReadyPattern
	for i, gram := range ExtractNgrams(tools, a.n) {
		key := strings.Join(gram, "\x1f")
		st, ok := a.patterns[key]
		if !ok {
			st = &patternState{argSamples: make([][]map[string]any, a.n)}
			a.patterns[key] = st
		}
		st.occurrences++
		st.sessions = append(st.sessions, s.ID)
		for step := 0; step < a.n; step++ {
			if args := s.Calls[i+step].Args; args != nil {
				st.argSamples[step] = append(st.argSamples[step], args)
			}
			st.totalLatencyMs += s.Calls[i+step].LatencyMs
		}

		if st.emitted {
			continue
		}
		effective := a.threshold
		for _, tool := range gram {
			if a.boosts[tool] > 0 {
				effective--
			}
		}
		if effective < 2 {
			effective = 2
		}
		if st.occurrences >= effective {
			st.emitted = true
			ready = append(ready, ReadyPattern{
				Tools:        gram,
				Occurrences:  st.occurrences,
				Sessions:     append([]string{}, st.sessions...),
				ArgSamples:   st.argSamples,
				AvgLatencyMs: st.totalLatencyMs / int64(st.occurrences),
			})
		}
	}
	return ready
}

type sessionBuf struct {
	calls    []Call
	lastSeen time.Time
}

// Aggregator groups trace events into sessions and detects completion by
// inactivity timeout (E05-F01-T02).
type Aggregator struct {
	timeout time.Duration

	mu       sync.Mutex
	sessions map[string]*sessionBuf
}

// NewAggregator creates an aggregator with the given inactivity timeout.
func NewAggregator(timeout time.Duration) *Aggregator {
	return &Aggregator{timeout: timeout, sessions: map[string]*sessionBuf{}}
}

// Add appends a call to its session buffer.
func (g *Aggregator) Add(sessionID string, c Call) {
	g.mu.Lock()
	defer g.mu.Unlock()
	buf, ok := g.sessions[sessionID]
	if !ok {
		buf = &sessionBuf{}
		g.sessions[sessionID] = buf
	}
	buf.calls = append(buf.calls, c)
	buf.lastSeen = time.Now()
}

// Completed drains and returns sessions inactive since before now-timeout.
func (g *Aggregator) Completed(now time.Time) []Session {
	g.mu.Lock()
	defer g.mu.Unlock()
	var done []Session
	for id, buf := range g.sessions {
		if now.Sub(buf.lastSeen) >= g.timeout {
			done = append(done, Session{ID: id, Calls: buf.calls})
			delete(g.sessions, id)
		}
	}
	return done
}
