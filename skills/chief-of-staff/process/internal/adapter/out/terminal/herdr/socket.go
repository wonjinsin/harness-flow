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
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", t.socket)
	if err != nil {
		return apperror.Wrap(err, "herdr_silent", "cannot go to %s", paneID)
	}
	defer func() { _ = conn.Close() }()
	var answer struct {
		Error *failure `json:"error"`
	}
	deadline, _ := ctx.Deadline()
	err = conn.SetDeadline(deadline)
	if err == nil {
		err = json.NewEncoder(conn).Encode(request{ID: "cos", Method: "pane.focus", Params: paneTarget{PaneID: paneID}})
	}
	if err == nil {
		err = json.NewDecoder(conn).Decode(&answer)
	}
	if err != nil {
		return apperror.Wrap(err, "herdr_silent", "cannot go to %s", paneID)
	}
	if answer.Error != nil {
		return answer.Error.toError()
	}
	return nil
}
