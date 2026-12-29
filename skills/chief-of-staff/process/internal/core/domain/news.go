package domain

import (
	"slices"
	"time"
)

// OwnPulls makes the pull requests the work of the session.
func (s *Session) OwnPulls(urls []string) {
	for _, url := range urls {
		if s.Pulls.Find(url) == nil {
			s.Pulls = append(s.Pulls, &Pull{URL: url, State: Unread})
		}
	}
	s.Stage, s.Phase = InPull, Working
	if s.Told == nil && kinds[s.Kind].hearsOldComments {
		s.Told = map[string]bool{}
	}
}

// Look takes in what GitHub says now. A pull request that is missing could not be read, and stays as it was known.
func (s *Session) Look(found Pulls, now time.Time) {
	hasMerged, isRead, known := false, false, map[string]bool{}
	for i, before := range s.Pulls {
		if next := found.Find(before.URL); next != nil {
			hasMerged = hasMerged || next.State == Merged && before.State != Merged
			isRead = true
			s.Pulls[i] = next.after(before, now)
			if before.State == Unread && !kinds[s.Kind].hearsOldComments {
				for _, need := range s.Pulls[i].needs(now) {
					known[need.ID] = true
				}
			}
		}
	}
	if hasMerged && kinds[s.Kind].mergeAnswers {
		s.Phase = Working
	}
	// What was told and is gone is news when it comes back. The first look at a pull request tells what an asked session
	// knew when it took that one.
	if s.Told != nil || isRead && kinds[s.Kind].ownsPulls {
		told := map[string]bool{}
		for _, p := range s.Pulls {
			for _, need := range p.possibleNeeds(now) {
				if s.Told[need.ID] || known[need.ID] {
					told[need.ID] = true
				}
			}
		}
		s.Told = told
	}
}

func (s *Session) needs(now time.Time) Needs {
	var needs Needs
	for _, p := range s.Pulls {
		needs = append(needs, p.needs(now)...)
	}
	return needs
}

// News is what a session has not heard yet, about one pull request or, without a URL, about itself. Text is what cos
// says about itself; the words about a pull request are the board's.
type News struct {
	PaneID    string
	SessionID string
	URL       string
	Text      string
	Needs     Needs
}

type NewsList []*News

// Checkup is what one check brings: the news of the open sessions, and the closed ones that got a comment. Failure says
// why GitHub did not answer. What needs no GitHub is there all the same.
type Checkup struct {
	News    NewsList
	Late    NewsList
	Failure error
}

// News stays until it was told. The comments of a reviewer who may still be writing wait.
func (s *Session) News(now time.Time) NewsList {
	if !kinds[s.Kind].ownsPulls || s.Told == nil {
		return nil
	}
	var news NewsList
	for _, p := range s.Pulls {
		needs := slices.DeleteFunc(p.needs(now), func(n *Need) bool {
			return s.Told[n.ID] || n.Kind == NeedsReply && p.isHeld(now)
		})
		if len(needs) > 0 {
			news = append(news, &News{PaneID: s.PaneID, SessionID: s.SessionID, URL: p.URL, Needs: needs})
		}
	}
	return news
}

// MarkTold keeps the needs as told, those that still are.
func (s *Session) MarkTold(ids []string, now time.Time) {
	if s.isGuest() && !slices.Contains(ids, s.reportNeed().ID) {
		return
	}
	if s.Told == nil {
		s.Told = map[string]bool{}
	}
	for _, need := range s.needs(now) {
		if slices.Contains(ids, need.ID) {
			s.Told[need.ID] = true
		}
	}
	s.ToldAt = now
}

// Step is how far the work is: design, build, pull request, approval, merge. It is 0 for a session without steps.
func (s *Session) Step() int {
	switch {
	case !s.HasWorktree():
		return 0
	case s.Stage == Build:
		return 2
	case s.Stage != InPull:
		return 1
	case s.Pulls.areOver():
		return 5
	case slices.ContainsFunc(s.Pulls, func(p *Pull) bool { return !p.isOver() && (p.State == Unread || !p.isApproved()) }):
		return 3
	}
	return 4
}

// comesBack reports whether a comment can open the closed session again.
func (s *Session) comesBack(now time.Time) bool { return kinds[s.Kind].ownsPulls && s.canResume(now) }

// PullsToAsk returns the pull requests that can still bring news, each once.
func (l *Ledger) PullsToAsk(panes Panes, now time.Time) []string {
	var urls []string
	for _, s := range l.Sessions {
		if panes.Find(s.PaneID) == nil && !s.comesBack(now) {
			continue
		}
		for _, p := range s.Pulls {
			// People still comment on my pull request after its merge. One of someone else is over then.
			isDone := p.State == Merged && !kinds[s.Kind].ownsPulls
			if !isDone && !slices.Contains(urls, p.URL) {
				urls = append(urls, p.URL)
			}
		}
	}
	return urls
}

// News returns what the open sessions have not heard yet about their pull requests. A session whose ID is not known
// cannot be told.
func (l *Ledger) News(panes Panes, now time.Time) NewsList {
	news := NewsList{}
	for _, s := range l.Sessions {
		if panes.Find(s.PaneID) != nil && s.SessionID != "" {
			news = append(news, s.News(now)...)
		}
	}
	return news
}

// Late returns the comments for closed sessions, one for each session. It opens again to hear them.
func (l *Ledger) Late(panes Panes, now time.Time) NewsList {
	late := NewsList{}
	for _, s := range l.Sessions {
		if panes.Find(s.PaneID) != nil || !s.comesBack(now) {
			continue
		}
		news := s.News(now)
		i := slices.IndexFunc(news, func(n *News) bool { return n.Needs[0].Kind == NeedsReply })
		if i >= 0 {
			late = append(late, news[i])
		}
	}
	return late
}
