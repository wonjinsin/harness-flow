package domain

import (
	"cmp"
	"slices"
	"time"

	"cos/internal/pkg/apperror"
	"cos/internal/pkg/oneline"
)

const (
	keptFor   = 3 * 24 * time.Hour
	seatLimit = 13
	// recalledFor is how long Claude surely keeps a conversation in which nothing happens. It drops one after 30 days.
	recalledFor = 28 * 24 * time.Hour
)

type Kind string

const (
	Ask    Kind = "ask"
	Work   Kind = "work"
	Review Kind = "review"
	// Added is a session that the user opened without cos and put on the board.
	Added Kind = "added"
)

// Everything that differs between the kinds is in this table.
var kinds = map[Kind]struct {
	takesSeat bool
	// ownsPulls makes its pull requests mine: the session hears their news and waits for their merge.
	ownsPulls bool
	// hearsOldComments makes a comment from before the session took the pull request news too.
	hearsOldComments bool
	// mergeAnswers makes the merge the answer to what the session last asked.
	mergeAnswers bool
	// endsWithPull makes the session over as soon as its pull requests are.
	endsWithPull bool
	// remindsWhenDone makes a report of done tell the session what to do before its last message.
	remindsWhenDone bool
	// isGuest means that cos did not open the session: it is followed and never closed or opened again.
	isGuest bool
	choice  Choice
}{
	Ask:    {takesSeat: true, ownsPulls: true, remindsWhenDone: true},
	Work:   {ownsPulls: true, hearsOldComments: true, mergeAnswers: true},
	Review: {takesSeat: true, endsWithPull: true, choice: Choice{Model: "opus", Effort: "xhigh"}},
	Added:  {isGuest: true},
}

func (k Kind) RemindsWhenDone() bool { return kinds[k].remindsWhenDone }

// Choice is the model and the effort of a session; an empty field leaves it to the default.
type Choice struct {
	Model  string
	Effort string
}

// Phase is what a session says about itself.
type Phase string

const (
	Design  Phase = "design"
	Build   Phase = "build"
	InPull  Phase = "pr"
	Working Phase = "working"
	Waiting Phase = "waiting"
	Author  Phase = "author"
	Reply   Phase = "reply"
	Merge   Phase = "merge"
	Done    Phase = "done"
)

// The states that are not a phase, and why a session waits or is done.
const (
	StateClosed    = "closed"
	stateIdle      = "idle"
	stateReady     = "ready"
	stateReview    = "review"
	stateExited    = "exited"
	stateBlocked   = "blocked"
	whyUncommitted = "uncommitted"
	whyMerged      = "merged"
	whyClosed      = "closed"
)

const (
	// aboutToWork is how long a session that was told something may take to start.
	aboutToWork = 30 * time.Second
	// comesUp is how long Claude may take to show up in a new pane.
	comesUp = 2 * time.Minute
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

// Session is one Claude session on the board. PaneID names it as long as cos remembers it.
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
	// ClosedAt is when the session closed, or when its pane was found gone. It is zero until then.
	ClosedAt time.Time
	Pulls    Pulls
	// Told holds the needs of its pull requests that the session heard. Nil means that nobody looked at them yet, and
	// what is there at the first look is known already.
	Told        map[string]bool
	ToldAt      time.Time
	Uncommitted int
	State       string
	// Why says what a waiting session waits for, or how a done one ended. It is empty when the session said it.
	Why   string
	Since time.Time
	// Opener is the pane of the session that asked for this one. It is empty when that was not a session of cos.
	Opener string
}

// NewSession makes a session that has not been given a pane yet.
func NewSession(kind Kind, repo, title string, now time.Time) *Session {
	return &Session{Kind: kind, Repo: repo, Title: oneline.Of(title), Phase: Working, Since: now}
}

func (s *Session) TakesSeat() bool { return kinds[s.Kind].takesSeat }

// Choose returns the model and the effort to start the session with: its kind fills what the choice leaves open.
func (s *Session) Choose(choice Choice) Choice {
	usual := kinds[s.Kind].choice
	return Choice{Model: cmp.Or(choice.Model, usual.Model), Effort: cmp.Or(choice.Effort, usual.Effort)}
}

// canResume counts from the last change of the state too: a pane can be found gone long after it was.
func (s *Session) canResume(now time.Time) bool {
	return !s.isGuest() && s.SessionID != "" && s.isRecent(now) && now.Sub(s.Since) < recalledFor
}

func (s *Session) isRecent(now time.Time) bool {
	return s.ClosedAt.IsZero() || now.Sub(s.ClosedAt) < keptFor
}

// Report keeps what the session says. A stage stays until the next one, whatever is said in between.
func (s *Session) Report(phase Phase, note string) {
	s.Phase = phase
	if phase.isStage() {
		s.Stage, s.Phase = phase, Working
	}
	s.Note = oneline.Of(note)
}

// Close keeps what it takes to resume the session. A nil pane is gone already, and so is what it could tell.
func (s *Session) Close(pane *Pane, now time.Time) {
	if pane != nil {
		s.Meet(pane)
	}
	if s.ClosedAt.IsZero() {
		s.ClosedAt = now
	}
}

// Meet keeps the ID of the conversation in the pane. It is not there yet right after Claude started, and that of
// another program names nothing that Claude can go on with.
func (s *Session) Meet(pane *Pane) {
	if pane.SessionID == "" || pane.Agent != "" && !pane.hasClaude() {
		return
	}
	if s.isGuest() && s.SessionID != "" && s.SessionID != pane.SessionID {
		s.startOver()
	}
	s.SessionID = pane.SessionID
}

// CheckResume refuses to open a conversation that the user went on with in another pane: Claude would run on it twice.
func (s *Session) CheckResume(panes Panes) error {
	for _, p := range panes {
		if s.SessionID != "" && s.SessionID == p.SessionID && p.hasClaude() {
			return apperror.Fail("goes_on", "the session of %s goes on in %s: end it there first", s.PaneID, p.ID)
		}
	}
	return nil
}

// Observe takes in what the terminal shows of an open session.
func (s *Session) Observe(pane *Pane, now time.Time) {
	state, why := s.judge(pane.Status, now)
	s.enter(state, why, now)
}

func (s *Session) enter(state, why string, now time.Time) {
	if state != s.State || why != s.Why {
		s.State, s.Why, s.Since = state, why, now
	}
}

func (s *Session) judge(status PaneStatus, now time.Time) (state, why string) {
	switch {
	case status == PaneWorking:
		return string(Working), ""
	case status == PaneBlocked:
		return stateBlocked, ""
	case now.Sub(s.ToldAt) < aboutToWork || len(s.News(now)) > 0:
		return string(Working), ""
	case kinds[s.Kind].ownsPulls && s.Stage == InPull:
		return s.judgePulls(now)
	case kinds[s.Kind].endsWithPull && s.Pulls.areOver():
		return s.judgeOver()
	case s.Phase == Working:
		return stateIdle, ""
	}
	return string(s.Phase), ""
}

// judgePulls tells whose turn it is. What can be merged and what the session asks come before what is wrong.
func (s *Session) judgePulls(now time.Time) (state, why string) {
	has := func(is func(*Pull) bool) bool { return slices.ContainsFunc(s.Pulls, is) }
	switch {
	case has(func(p *Pull) bool { return p.IsReady(now) }):
		return stateReady, ""
	case s.Phase == Waiting:
		return string(Waiting), ""
	case has(func(p *Pull) bool { return p.HasLateComment }):
		return string(Waiting), string(NeedsReply)
	case s.Pulls.areOver():
		return s.judgeOver()
	}
	for _, kind := range []NeedKind{NeedsReply, NeedsRebase, NeedsFix} {
		if has(func(p *Pull) bool { return p.State == Open && s.isBlockedBy(p, kind, now) }) {
			return string(Waiting), string(kind)
		}
	}
	return stateReview, ""
}

// isBlockedBy counts only what the session heard. With news to hear it is about to work, so what it has not heard by
// now are comments whose reviewer may still be writing.
func (s *Session) isBlockedBy(p *Pull, kind NeedKind, now time.Time) bool {
	return slices.ContainsFunc(p.needs(now), func(n *Need) bool { return n.Kind == kind && s.Told[n.ID] })
}

// judgeOver tells how a session ended whose pull requests are all over.
func (s *Session) judgeOver() (state, why string) {
	if s.Uncommitted > 0 {
		return string(Waiting), whyUncommitted
	}
	if slices.ContainsFunc(s.Pulls, func(p *Pull) bool { return p.State != Merged }) {
		return string(Done), whyClosed
	}
	return string(Done), whyMerged
}

type Sessions []*Session
