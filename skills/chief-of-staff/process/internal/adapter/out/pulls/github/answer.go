package github

import (
	"cmp"
	"slices"
	"time"

	"cos/internal/core/domain"
)

type account struct {
	Login string `json:"login"`
	Type  string `json:"__typename"`
}

type post struct {
	ID string `json:"id"`
	// Author is null when the account is gone.
	Author      *account  `json:"author"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"createdAt"`
	PublishedAt time.Time `json:"publishedAt"`
	SubmittedAt time.Time `json:"submittedAt"`
	Comments    struct {
		Count int `json:"totalCount"`
	} `json:"comments"`
}

func (p *post) toDomain() *domain.Post {
	// What is written in a review can be read only once the review is submitted.
	at := cmp.Or(p.SubmittedAt, p.PublishedAt, p.CreatedAt)
	return &domain.Post{
		ID:        p.ID,
		Author:    nameOf(p.Author),
		IsPerson:  p.Author != nil && p.Author.Type == "User",
		Body:      p.Body,
		At:        at,
		HasInline: p.Comments.Count > 0,
	}
}

func nameOf(author *account) string {
	if author == nil {
		return "ghost"
	}
	return author.Login
}

type posts []*post

func (ps posts) toDomain() domain.Posts {
	var found domain.Posts
	for _, p := range ps {
		found = append(found, p.toDomain())
	}
	return found
}

// failure is a field that GitHub could not tell, which is null in the answer. Its path starts with the pull request.
type failure struct {
	Path []any `json:"path"`
}

type failures []*failure

// partsOf returns the fields of the pull request that are missing or that miss something inside.
func (fs failures) partsOf(name string) []string {
	var parts []string
	for _, f := range fs {
		if len(f.Path) > 1 && f.Path[0] == name {
			part, _ := f.Path[1].(string)
			parts = append(parts, part)
		}
	}
	return parts
}

// checksPart is the field of a pull request that holds its checks.
const checksPart = "commits"

type pull struct {
	missing        []string
	State          string    `json:"state"`
	MergedAt       time.Time `json:"mergedAt"`
	IsDraft        bool      `json:"isDraft"`
	Mergeable      string    `json:"mergeable"`
	Head           string    `json:"headRefOid"`
	Decision       string    `json:"reviewDecision"`
	ReviewRequests struct {
		Count int `json:"totalCount"`
	} `json:"reviewRequests"`
	Opinions struct {
		Nodes []struct {
			Author *account `json:"author"`
			State  string   `json:"state"`
			Commit struct {
				ID string `json:"oid"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"latestOpinionatedReviews"`
	Reviews struct {
		Nodes posts `json:"nodes"`
	} `json:"reviews"`
	Comments struct {
		Nodes posts `json:"nodes"`
	} `json:"comments"`
	Threads struct {
		Nodes []struct {
			IsResolved bool `json:"isResolved"`
			Comments   struct {
				Nodes posts `json:"nodes"`
			} `json:"comments"`
		} `json:"nodes"`
	} `json:"reviewThreads"`
	Commits struct {
		Nodes []struct {
			Commit struct {
				Checks *struct {
					State string `json:"state"`
				} `json:"statusCheckRollup"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
}

func (p *pull) toFacts(url string) *domain.PullFacts {
	facts := &domain.PullFacts{
		URL:               url,
		State:             domain.PullState(p.State),
		MergedAt:          p.MergedAt,
		IsDraft:           p.IsDraft,
		Checks:            p.checks(),
		Head:              p.Head,
		Decision:          domain.Decision(p.Decision),
		HasPendingRequest: p.ReviewRequests.Count > 0,
		Reviews:           p.Reviews.Nodes.toDomain(),
		Comments:          p.Comments.Nodes.toDomain(),
	}
	switch p.Mergeable {
	case "CONFLICTING":
		facts.Conflict = domain.Yes
	case "MERGEABLE":
		facts.Conflict = domain.No
	}
	for _, o := range p.Opinions.Nodes {
		// A dismissed review is no opinion any more.
		if o.State == "APPROVED" || o.State == "CHANGES_REQUESTED" {
			opinion := &domain.Opinion{Author: nameOf(o.Author), IsApproval: o.State == "APPROVED", Head: o.Commit.ID}
			facts.Opinions = append(facts.Opinions, opinion)
		}
	}
	for _, thread := range p.Threads.Nodes {
		if !thread.IsResolved {
			facts.Threads = append(facts.Threads, thread.Comments.Nodes.toDomain()...)
		}
	}
	return facts
}

// checks reads a state that nobody knows here as a failure, so that it is looked at.
func (p *pull) checks() domain.Checks {
	if slices.Contains(p.missing, checksPart) {
		return domain.ChecksUnknown
	}
	if len(p.Commits.Nodes) == 0 || p.Commits.Nodes[0].Commit.Checks == nil {
		return domain.ChecksNone
	}
	known := map[string]domain.Checks{
		"SUCCESS":  domain.ChecksOK,
		"PENDING":  domain.ChecksRunning,
		"EXPECTED": domain.ChecksRunning,
	}
	return cmp.Or(known[p.Commits.Nodes[0].Commit.Checks.State], domain.ChecksFailed)
}
