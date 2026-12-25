package herdr

import (
	"context"
	"encoding/json"
	"net"

	"cos/internal/pkg/apperror"
)

type request struct {
	ID     string     `json:"id"`
	Method string     `json:"method"`
	Params paneTarget `json:"params"`
}

type paneTarget struct {
	PaneID string `json:"pane_id"`
}

// focusPane asks over the socket, as the herdr program goes only to panes that have an agent.
func (t *Terminal) focusPane(ctx context.Context, paneID string) error {
	refused, err := t.send(ctx, request{ID: "cos", Method: "pane.focus", Params: paneTarget{PaneID: paneID}})
	if err != nil {
		return apperror.Wrap(err, "herdr_silent", "cannot go to %s", paneID)
	}
	if refused != nil {
		return refused.toError()
	}
	return nil
}

// send returns why herdr refused; nil means that it did not.
func (t *Terminal) send(ctx context.Context, call request) (*failure, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", t.socket)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(conn).Encode(call); err != nil {
		return nil, err
	}
	var answer struct {
		Error *failure `json:"error"`
	}
	err = json.NewDecoder(conn).Decode(&answer)
	return answer.Error, err
}
