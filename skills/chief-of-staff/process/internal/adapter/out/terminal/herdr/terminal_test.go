package herdr_test

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"testing"

	"cos/internal/adapter/out/terminal/herdr"
	"cos/internal/pkg/apperror"
)

// noAgent puts a herdr in PATH that knows no agent, and returns a socket where herdr gives the answer. What it was
// asked comes out of the channel.
func noAgent(t *testing.T, answer string) (string, <-chan string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\necho '{\"error\": {\"code\": \"agent_not_found\", \"message\": \"no agent\"}}' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "herdr"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	// The path of a socket can only be short, and the folders of tests are not.
	folder, err := os.MkdirTemp("/tmp", "cos")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	socket := filepath.Join(folder, "herdr.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	asked := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		line, _ := bufio.NewReader(conn).ReadString('\n')
		asked <- line
		_, _ = conn.Write([]byte(answer + "\n"))
	}()
	return socket, asked
}

func TestTerminal_Focus(t *testing.T) {
	t.Run("a pane whose claude ended is gone to over the socket", func(t *testing.T) {
		socket, asked := noAgent(t, `{"id": "cos", "result": {"type": "pane_info"}}`)
		if err := herdr.NewTerminal(socket).Focus(t.Context(), "w1:p2"); err != nil {
			t.Fatal(err)
		}
		want := `{"id":"cos","method":"pane.focus","params":{"pane_id":"w1:p2"}}` + "\n"
		if got := <-asked; got != want {
			t.Errorf("asked %s; want %s", got, want)
		}
	})
	t.Run("a pane that is gone is told", func(t *testing.T) {
		socket, _ := noAgent(t, `{"id": "cos", "error": {"code": "pane_not_found", "message": "pane w1:p2 not found"}}`)
		err := herdr.NewTerminal(socket).Focus(t.Context(), "w1:p2")
		if !apperror.Has(err, "herdr_refused") || err.Error() != "herdr: pane w1:p2 not found" {
			t.Errorf("error %v", err)
		}
	})
	t.Run("a herdr that does not listen is told", func(t *testing.T) {
		noAgent(t, "")
		err := herdr.NewTerminal("/tmp/cos-no-such.sock").Focus(t.Context(), "w1:p2")
		if !apperror.Has(err, "herdr_silent") {
			t.Errorf("error %v", err)
		}
	})
}
