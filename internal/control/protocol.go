package control

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

const Version = 1

type Request struct {
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Command   string `json:"command"`
	Node      string `json:"node,omitempty"`
	Interface string `json:"interface,omitempty"`
	Target    string `json:"target,omitempty"`
	Action    string `json:"action,omitempty"`
	Tab       int    `json:"tab,omitempty"`
	Text      string `json:"text,omitempty"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Response struct {
	Version int    `json:"version"`
	ID      string `json:"id"`
	OK      bool   `json:"ok"`
	Error   *Error `json:"error,omitempty"`
	Text    string `json:"text,omitempty"`
}

type Event struct {
	Version   int    `json:"version"`
	Event     string `json:"event"`
	ID        string `json:"id,omitempty"`
	Node      string `json:"node,omitempty"`
	Interface string `json:"interface,omitempty"`
	Target    string `json:"target,omitempty"`
	Message   string `json:"message,omitempty"`
	Text      string `json:"text,omitempty"`
}

func WriteJSONL(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}

func ReadJSONL(r io.Reader, value any) error {
	return json.NewDecoder(bufio.NewReader(r)).Decode(value)
}

type Writer struct {
	mu sync.Mutex
	w  io.Writer
}

func (w *Writer) Write(value any) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return WriteJSONL(w.w, value)
}
