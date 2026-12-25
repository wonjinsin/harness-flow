// Package github reads pull requests with gh, which holds the account of the user.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"cos/internal/core/domain"
	outport "cos/internal/core/port/out"
	"cos/internal/pkg/apperror"
	"cos/internal/pkg/program"
)

const limit = 20 * time.Second

const fields = `fragment pull on PullRequest {
	state mergedAt isDraft mergeable headRefOid reviewDecision
	reviewRequests(first: 1) { totalCount }
	latestOpinionatedReviews(first: 20) { nodes { author { login } state commit { oid } } }
	reviews(last: 30) { nodes { id author { login __typename } body submittedAt comments { totalCount } } }
	comments(last: 50) { nodes { id author { login __typename } body createdAt } }
	reviewThreads(last: 100) { nodes {
		isResolved comments(last: 1) { nodes { id author { login __typename } createdAt publishedAt } }
	} }
	commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
}`

type PullProvider struct{}

var _ outport.PullProvider = (*PullProvider)(nil)

func NewPullProvider() *PullProvider { return &PullProvider{} }

// Look asks for all of them in one request.
func (p *PullProvider) Look(ctx context.Context, urls []string) (domain.Pulls, error) {
	call := program.Call{Args: []string{"gh", "api", "graphql", "-f", "query=" + queryFor(len(urls))}, Limit: limit}
	for i, url := range urls {
		call.Args = append(call.Args, "-f", fmt.Sprintf("u%d=%s", i, url))
	}
	result, err := program.Run(ctx, call)
	if err != nil {
		return nil, err
	}
	// gh fails when one of the links cannot be read, and still prints the others.
	var answer struct {
		Data   map[string]json.RawMessage `json:"data"`
		Errors failures                   `json:"errors"`
	}
	var viewer account
	if json.Unmarshal([]byte(result.Stdout), &answer) != nil || json.Unmarshal(answer.Data["viewer"], &viewer) != nil ||
		viewer.Login == "" {
		if result.ExitCode != 0 {
			return nil, program.Failure(call, result)
		}
		return nil, apperror.Fail("github_silent", "gh: the answer has no data")
	}
	pulls := domain.Pulls{}
	for i, url := range urls {
		var found pull
		name := fmt.Sprintf("p%d", i)
		if json.Unmarshal(answer.Data[name], &found) != nil || found.State == "" {
			continue
		}
		facts, missing := found.toFacts(url), answer.Errors.partsOf(name)
		if slices.Contains(missing, "commits") {
			facts.Checks = domain.ChecksUnknown
		}
		// What is missing anywhere else would look like nothing there, as no open comments.
		if !slices.ContainsFunc(missing, func(part string) bool { return part != "commits" }) {
			pulls = append(pulls, domain.NewPull(facts, viewer.Login))
		}
	}
	return pulls, nil
}

func queryFor(count int) string {
	var variables, asked strings.Builder
	for i := range count {
		fmt.Fprintf(&variables, " $u%d: URI!", i)
		fmt.Fprintf(&asked, " p%d: resource(url: $u%d) { ...pull }", i, i)
	}
	return fmt.Sprintf("query(%s) { viewer { login }%s }\n%s", strings.TrimSpace(variables.String()), &asked, fields)
}
