package agent

import (
	"fmt"
)

// meter is what the model sees about its own consumption, once per turn.
type meter struct {
	TotalTurns int     `json:"totalTurns"`
	Turn       int     `json:"turn"`
	Context    int64   `json:"context"`
	In         int64   `json:"in"`
	Cached     int64   `json:"cached"`
	Out        int64   `json:"out"`
	Duration   float64 `json:"-"`
}

func (m *meter) add(u ModelUsage) {
	m.Context = u.Input // the last request's input is the current context size
	m.In += u.Input
	m.Cached += u.Cached
	m.Out += u.Output
}

// line is the status line appended after every turn. Copilot bills in
// premium requests / AI credits, so there is no dollar figure here.
func (m *meter) line(window int64) string {
	w := ""
	if window > 0 {
		w = " / " + commas(window)
	}
	return fmt.Sprintf("[harness] %d total turns | %d turns for this request | context %s%s tokens | total in %s (cached %s) out %s | %.1f min elapsed",
		m.TotalTurns, m.Turn, commas(m.Context), w, commas(m.In), commas(m.Cached), commas(m.Out), m.Duration)
}

func commas(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
