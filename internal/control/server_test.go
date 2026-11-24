package control

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestServerHandshakeAndRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "control.sock")
	s, err := Listen(path, func(req Request) Response {
		return Response{Version: Version, ID: req.ID, OK: req.Command == "ping"}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("socket mode = %o, want 600", mode)
	}

	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	dec := json.NewDecoder(bufio.NewReader(conn))
	var hello Event
	if err := dec.Decode(&hello); err != nil {
		t.Fatal(err)
	}
	if hello.Event != "hello" {
		t.Fatalf("hello = %#v", hello)
	}
	if err := WriteJSONL(conn, Request{Version: Version, ID: "1", Command: "ping"}); err != nil {
		t.Fatal(err)
	}
	var response Response
	if err := dec.Decode(&response); err != nil {
		t.Fatal(err)
	}
	if !response.OK || response.ID != "1" {
		t.Fatalf("response = %#v", response)
	}
}

func TestServerRemovesSocketOnClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "control.sock")
	s, err := Listen(path, func(Request) Response { return Response{Version: Version, OK: true} })
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("socket still exists, stat error = %v", err)
	}
}

func TestServerRejectsNonSocketPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "control")
	if err := os.WriteFile(path, []byte("not a socket"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(path, nil); err == nil {
		t.Fatal("expected non-socket path error")
	}
}
