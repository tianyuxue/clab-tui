package control

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
)

type Handler func(Request) Response

type Server struct {
	path    string
	ln      net.Listener
	handler Handler

	mu   sync.Mutex
	conn net.Conn
	out  *Writer

	closeOnce sync.Once
	closeErr  error
}

func Listen(path string, handler Handler) (*Server, error) {
	if path == "" {
		return nil, errors.New("control socket path is empty")
	}
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return nil, fmt.Errorf("create control socket directory: %w", err)
	}
	if info, err := os.Stat(path); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("control socket path exists and is not a socket: %s", path)
		}
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("remove stale control socket: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("stat control socket: %w", err)
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on control socket: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(path)
		return nil, fmt.Errorf("chmod control socket: %w", err)
	}
	s := &Server{path: path, ln: ln, handler: handler}
	go s.acceptLoop()
	return s, nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		if s.conn != nil {
			s.mu.Unlock()
			_ = conn.Close()
			continue
		}
		s.conn = conn
		s.out = &Writer{w: conn}
		s.mu.Unlock()
		_ = s.out.Write(Event{Version: Version, Event: "hello"})
		s.handle(conn)
		s.mu.Lock()
		if s.conn == conn {
			s.conn = nil
			s.out = nil
		}
		s.mu.Unlock()
		_ = conn.Close()
	}
}

func (s *Server) handle(conn net.Conn) {
	dec := json.NewDecoder(bufio.NewReader(conn))
	for {
		var req Request
		if err := dec.Decode(&req); err != nil {
			return
		}
		var response Response
		if s.handler == nil {
			response = Response{
				Version: Version,
				ID:      req.ID,
				Error:   &Error{Code: "unavailable", Message: "control handler is unavailable"},
			}
		} else {
			response = s.handler(req)
			response.Version = Version
			response.ID = req.ID
		}
		s.mu.Lock()
		out := s.out
		s.mu.Unlock()
		if out == nil || out.Write(response) != nil {
			return
		}
	}
}

func (s *Server) Emit(event Event) error {
	s.mu.Lock()
	out := s.out
	s.mu.Unlock()
	if out == nil {
		return errors.New("control client is not connected")
	}
	return out.Write(event)
}

func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		s.closeErr = s.ln.Close()
		s.mu.Lock()
		if s.conn != nil {
			_ = s.conn.Close()
		}
		s.mu.Unlock()
		if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) && s.closeErr == nil {
			s.closeErr = err
		}
	})
	return s.closeErr
}
