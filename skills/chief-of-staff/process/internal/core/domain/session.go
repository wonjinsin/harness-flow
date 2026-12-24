package domain

import "time"

const (
	keptFor    = 3 * 24 * time.Hour
	activeStep = time.Minute
	seatLimit  = 13
)

type Kind string

const (
	Ask  Kind = "ask"
	Work Kind = "work"
)

// Everything that differs between the kinds is in this table.
var kinds = map[Kind]struct {
	takesSeat bool
	choice    Choice
}{
	Ask:  {takesSeat: true},
	Work: {},
}

// Choice is the model and the effort of a session; an empty field leaves it to the default.
type Choice struct {
	Model  string
	Effort string
}

// Over fills what the choice leaves open from the defaults of a kind.
func (c Choice) Over(defaults Choice) Choice {
	if c.Model == "" {
		c.Model = defaults.Model
	}
	if c.Effort == "" {
		c.Effort = defaults.Effort
	}
	return c
}

// Phase is what a session says about itself.
type Phase string

const (
	Design      Phase = "design"
	Build       Phase = "build"
	InPull      Phase = "pr"
	Working     Phase = "working"
	Waiting     Phase = "waiting"
	Author      Phase = "author"
	Reply       Phase = "reply"
	Merge       Phase = "merge"
	Done        Phase = "done"
	stateIdle         = "idle"
	StateClosed       = "closed"
)

// IsReportable reports whether a session may say the phase. Working is what cos concludes, not what is said.
func (p Phase) IsReportable() bool {
	switch p {
	case Design, Build, InPull, Waiting, Author, Reply, Merge, Done:
		return true
	}
	return false
}

func (p Phase) isStage() bool { return p == Design || p == Build || p == InPull }

// Session is one Claude session that cos opened. PaneID names it as long as cos remembers it.
type Session struct {
	PaneID    string
	Kind      Kind
	Repo      string
	Folder    string
	Branch    string
	Title     string
	Note      string
	Phase     Phase
	Stage     Phase
	SessionID string
	ActiveAt  time.Time
	State     string
	Since     time.Time
}

// NewSession makes a session that has not been given a pane yet.
func NewSession(kind Kind, repo, title string, now time.Time) *Session {
	return &Session{Kind: kind, Repo: repo, Title: OneLine(title), Phase: Working, ActiveAt: now}
}

func (s *Session) TakesSeat() bool { return kinds[s.Kind].takesSeat }

// Choose returns the model and the effort to start the session with.
func (s *Session) Choose(choice Choice) Choice { return choice.Over(kinds[s.Kind].choice) }

func (s *Session) canResume(now time.Time) bool { return s.SessionID != "" && s.isRecent(now) }

func (s *Session) isRecent(now time.Time) bool { return now.Sub(s.ActiveAt) < keptFor }

// Report keeps what the session says. A stage stays until the next one, whatever is said in between.
func (s *Session) Report(phase Phase, note string) {
	s.Phase = phase
	if phase.isStage() {
		s.Stage, s.Phase = phase, Working
	}
	s.Note = OneLine(note)
}

// Close keeps what it takes to resume the session. A nil pane is gone already, and so is what it could tell.
func (s *Session) Close(pane *Pane, now time.Time) {
	if pane == nil {
		return
	}
	if pane.SessionID != "" {
		s.SessionID = pane.SessionID
	}
	s.ActiveAt = now
}

// Observe takes in what the terminal shows of an open session.
func (s *Session) Observe(pane *Pane, now time.Time) {
	if state := s.judge(pane.Status); state != s.State {
		s.State, s.Since = state, now
	}
	if pane.SessionID != "" {
		s.SessionID = pane.SessionID
	}
	if now.Sub(s.ActiveAt) >= activeStep {
		s.ActiveAt = now
	}
}

func (s *Session) judge(status string) string {
	if status == "working" || status == "blocked" {
		return status
	}
	if s.Phase == Working {
		return stateIdle
	}
	return string(s.Phase)
}

type Sessions []*Session
