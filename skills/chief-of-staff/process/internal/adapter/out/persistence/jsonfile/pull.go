package jsonfile

import (
	"cos/internal/core/domain"
	"cos/internal/pkg/epoch"
)

type pull struct {
	URL           string           `json:"url"`
	State         domain.PullState `json:"state"`
	IsDraft       bool             `json:"draft,omitempty"`
	Checks        domain.Checks    `json:"ci,omitempty"`
	Conflict      domain.Answer    `json:"conflict,omitempty"`
	Approved      []string         `json:"approved,omitempty"`
	NeedsApproval bool             `json:"needs_approval,omitempty"`
	HasEnough     bool             `json:"enough,omitempty"`
	Comments      map[string]int   `json:"comments,omitempty"`
	OpenPosts     []string         `json:"open,omitempty"`
	HasLate       bool             `json:"late,omitempty"`
	AskedAt       int64            `json:"asked_at,omitempty"`
	Head          string           `json:"head,omitempty"`
	HeadSeenAt    int64            `json:"head_seen_at,omitempty"`
}

type pulls []*pull

func newPulls(known domain.Pulls) pulls {
	var stored pulls
	for _, p := range known {
		stored = append(stored, &pull{
			URL:           p.URL,
			State:         p.State,
			IsDraft:       p.IsDraft,
			Checks:        p.Checks,
			Conflict:      p.Conflict,
			Approved:      p.Approved,
			NeedsApproval: p.NeedsApproval,
			HasEnough:     p.HasEnoughApprovals,
			Comments:      p.Comments,
			OpenPosts:     p.OpenPosts,
			HasLate:       p.HasLateComment,
			AskedAt:       epoch.Seconds(p.AskedAt),
			Head:          p.Head,
			HeadSeenAt:    epoch.Seconds(p.HeadSeenAt),
		})
	}
	return stored
}

func (ps pulls) toDomain() domain.Pulls {
	var known domain.Pulls
	for _, p := range ps {
		known = append(known, &domain.Pull{
			URL:                p.URL,
			State:              p.State,
			IsDraft:            p.IsDraft,
			Checks:             p.Checks,
			Conflict:           p.Conflict,
			Approved:           p.Approved,
			NeedsApproval:      p.NeedsApproval,
			HasEnoughApprovals: p.HasEnough,
			Comments:           p.Comments,
			OpenPosts:          p.OpenPosts,
			HasLateComment:     p.HasLate,
			AskedAt:            epoch.Time(p.AskedAt),
			Head:               p.Head,
			HeadSeenAt:         epoch.Time(p.HeadSeenAt),
		})
	}
	return known
}
