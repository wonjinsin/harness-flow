package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	// heldFor is how long a reviewer may go on writing after a comment.
	heldFor = 5 * time.Minute
	// checksAppear is how long the checks of a new commit take to show up. A repository without any has none after it.
	checksAppear = 2 * time.Minute
)

type PullState string

const (
	Unread PullState = "UNKNOWN"
	Open   PullState = "OPEN"
	Merged PullState = "MERGED"
	Closed PullState = "CLOSED"
)

type Checks string

const (
	ChecksOK      Checks = "ok"
	ChecksRunning Checks = "running"
	ChecksFailed  Checks = "failed"
	ChecksNone    Checks = "none"
	// ChecksUnknown means that GitHub did not let cos read them.
	ChecksUnknown Checks = "unknown"
)

// Answer is yes, no, or not known.
type Answer string

const (
	Unknown Answer = ""
	No      Answer = "no"
	Yes     Answer = "yes"
)

// Decision is what GitHub says about the approvals it requires. It is empty when it requires none.
type Decision string

const (
	Approved       Decision = "APPROVED"
	ReviewRequired Decision = "REVIEW_REQUIRED"
)

// Post is something a person or a bot wrote on a pull request.
type Post struct {
	ID       string
	Author   string
	IsPerson bool
	Body     string
	At       time.Time
	// HasInline marks a review whose body only sums up its comments in the code.
	HasInline bool
}

type Posts []*Post

// Opinion is the last approval, or request for changes, of one reviewer.
type Opinion struct {
	Author     string
	IsApproval bool
	Head       string
}

type Opinions []*Opinion

// PullFacts is what GitHub tells about a pull request, before anything is concluded from it.
type PullFacts struct {
	URL               string
	State             PullState
	MergedAt          time.Time
	IsDraft           bool
	Checks            Checks
	Conflict          Answer
	Head              string
	Decision          Decision
	HasPendingRequest bool
	Opinions          Opinions
	Reviews           Posts
	Comments          Posts
	// Threads holds the last post of every thread in the code that is not resolved.
	Threads Posts
}

// Pull is what cos knows of a pull request. It is Unread until GitHub answered once.
type Pull struct {
	URL                string
	State              PullState
	IsDraft            bool
	Checks             Checks
	Conflict           Answer
	Approved           []string
	NeedsApproval      bool
	HasEnoughApprovals bool
	// Comments counts the open posts by author, and OpenPosts has their IDs.
	Comments       map[string]int
	OpenPosts      []string
	HasLateComment bool
	AskedAt        time.Time
	Head           string
	HeadSeenAt     time.Time
}

// NewPull concludes what the user, me, has to know. Only an approval of the newest commit counts.
func NewPull(f *PullFacts, me string) *Pull {
	p := &Pull{URL: f.URL, State: f.State, IsDraft: f.IsDraft, Checks: f.Checks, Conflict: f.Conflict, Head: f.Head}
	p.HasEnoughApprovals = f.Decision == "" || f.Decision == Approved
	p.NeedsApproval = !p.HasEnoughApprovals || f.HasPendingRequest || slices.ContainsFunc(f.Reviews, func(r *Post) bool {
		return r.IsPerson && r.Author != me
	})
	for _, o := range f.Opinions {
		if o.IsApproval && o.Head == f.Head {
			p.Approved = append(p.Approved, o.Author)
		}
		if !o.IsApproval {
			p.HasEnoughApprovals = false
		}
	}
	p.Comments = map[string]int{}
	for _, post := range f.openPosts(me) {
		p.OpenPosts = append(p.OpenPosts, post.ID)
		p.Comments[post.Author]++
		if post.At.After(p.AskedAt) {
			p.AskedAt = post.At
		}
		if f.State == Merged && post.At.After(f.MergedAt) {
			p.HasLateComment = true
		}
	}
	return p
}

// openPosts returns what nobody answered: threads in the code whose last post is not mine, and what others asked
// outside the code after my last comment there.
func (f *PullFacts) openPosts(me string) Posts {
	var open Posts
	for _, last := range f.Threads {
		if last.Author != me {
			open = append(open, last)
		}
	}
	var answeredAt time.Time
	for _, c := range f.Comments {
		isCommand := strings.HasPrefix(c.Body, ".")
		if c.Author == me && !isCommand && c.At.After(answeredAt) {
			answeredAt = c.At
		}
	}
	for _, post := range slices.Concat(f.Comments, f.Reviews) {
		if post.Author != me && post.IsPerson && !post.HasInline && post.At.After(answeredAt) && post.asks() {
			open = append(open, post)
		}
	}
	return open
}

var emojiName = regexp.MustCompile(`:[a-z0-9_+-]+:`)

// asks reports whether the post wants anything besides saying thanks or yes.
func (p *Post) asks() bool {
	words := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, emojiName.ReplaceAllString(strings.ToLower(p.Body), ""))
	return !slices.Contains([]string{"", "lgtm", "approved", "looksgood", "looksgoodtome", "thanks", "thankyou"}, words)
}

func (p *Pull) isOver() bool { return p.State == Merged || p.State == Closed }

func (p *Pull) isApproved() bool {
	return p.HasEnoughApprovals && (!p.NeedsApproval || len(p.Approved) > 0)
}

// IsReady reports whether the user can merge it. What is not known yet keeps it from being ready.
func (p *Pull) IsReady(now time.Time) bool {
	hasPassed := p.Checks == ChecksOK || p.Checks == ChecksNone && now.Sub(p.HeadSeenAt) >= checksAppear
	return p.State == Open && !p.IsDraft && p.Conflict == No && hasPassed && len(p.OpenPosts) == 0 && p.isApproved()
}

// isHeld reports whether the reviewer may still be writing.
func (p *Pull) isHeld(now time.Time) bool { return p.State == Open && now.Sub(p.AskedAt) < heldFor }

// after returns the new look with what only the look before can tell.
func (p *Pull) after(before *Pull, now time.Time) *Pull {
	next := *p
	next.HeadSeenAt = now
	if before.Head == p.Head && !before.HeadSeenAt.IsZero() {
		next.HeadSeenAt = before.HeadSeenAt
	}
	// GitHub works out the conflict again after every push here or to the base. Until then a conflict stays one.
	if p.Conflict == Unknown && before.Conflict == Yes {
		next.Conflict = Yes
	}
	return &next
}

type NeedKind string

const (
	NeedsReply  NeedKind = "comments"
	NeedsFix    NeedKind = "ci"
	NeedsRebase NeedKind = "conflict"
	NeedsMerge  NeedKind = "ready"
	// NeedsReport is about no pull request: an added session was not started with the rules that say how to report.
	NeedsReport NeedKind = "report"
)

// Need is one thing that a session has to hear once. The ID changes when it is another one.
type Need struct {
	ID   string
	Kind NeedKind
}

type Needs []*Need

func (p *Pull) needs(now time.Time) Needs {
	var needs Needs
	if p.State == Open || p.State == Merged {
		for _, id := range p.OpenPosts {
			needs = append(needs, &Need{ID: id, Kind: NeedsReply})
		}
	}
	if p.State != Open {
		return needs
	}
	if p.Checks == ChecksFailed {
		needs = append(needs, &Need{ID: "ci " + p.Head, Kind: NeedsFix})
	}
	if p.Conflict == Yes {
		needs = append(needs, &Need{ID: "conflict " + p.URL, Kind: NeedsRebase})
	}
	if p.IsReady(now) {
		needs = append(needs, &Need{ID: "ready " + p.Head, Kind: NeedsMerge})
	}
	return needs
}

// possibleNeeds adds the needs that are there or not, depending on what GitHub does not tell now.
func (p *Pull) possibleNeeds(now time.Time) Needs {
	guess := *p
	if p.Conflict == Unknown {
		guess.Conflict = No
	}
	if p.Checks != ChecksUnknown {
		return guess.needs(now)
	}
	guess.Checks = ChecksFailed
	needs := guess.needs(now)
	guess.Checks = ChecksOK
	return append(needs, guess.needs(now)...)
}

type Pulls []*Pull

// Find returns the pull request; nil means that it is not among them.
func (ps Pulls) Find(url string) *Pull {
	for _, p := range ps {
		if p.URL == url {
			return p
		}
	}
	return nil
}

func (ps Pulls) areOver() bool {
	return len(ps) > 0 && !slices.ContainsFunc(ps, func(p *Pull) bool { return !p.isOver() })
}
