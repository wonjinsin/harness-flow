//go:build integration

package integration_test

import (
	"strings"
	"testing"
)

func TestOpener(t *testing.T) {
	t.Parallel()
	t.Run("a session that opens another is named as its opener on the board", func(t *testing.T) {
		h, _ := withRepo(t)
		first := h.ok("ask", "api", h.request("why?"), "why")
		second := h.okFrom(first, "work", "api", "fix/part", h.request("fix a part"), "part")
		row := []string{"2", second, "idle", "work", "api", "part", "id-" + second, "", first}
		contains(t, h.ok("list"), strings.Join(row, "\t"))
		rows := h.rows()
		equal(t, []any{rows[0]["opener"], rows[1]["opener"]}, []any{"", first})
	})
}
