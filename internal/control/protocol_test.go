package control

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestJSONLRequestRoundTrip(t *testing.T) {
	in := Request{
		Version:   1,
		ID:        "step-1",
		Command:   "select",
		Node:      "sw1",
		Interface: "eth3",
	}

	var buf bytes.Buffer
	if err := WriteJSONL(&buf, in); err != nil {
		t.Fatal(err)
	}

	var got Request
	if err := ReadJSONL(&buf, &got); err != nil {
		t.Fatal(err)
	}
	if got != in {
		t.Fatalf("got %#v, want %#v", got, in)
	}
}

func TestResponseErrorIsStructured(t *testing.T) {
	var got Response
	data := []byte(`{"version":1,"id":"x","ok":false,"error":{"code":"unknown_command","message":"nope"}}` + "\n")
	if err := ReadJSONL(bytes.NewReader(data), &got); err != nil {
		t.Fatal(err)
	}
	if got.OK || got.Error == nil || got.Error.Code != "unknown_command" {
		t.Fatalf("response = %#v", got)
	}
}

func TestEventHasVersion(t *testing.T) {
	data, err := json.Marshal(Event{Version: 1, Event: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"version":1`)) {
		t.Fatalf("event JSON = %s", data)
	}
}

func TestResponseCarriesScreenText(t *testing.T) {
	var got Response
	data := []byte(`{"version":1,"id":"1","ok":true,"text":"2 packets transmitted"}` + "\n")
	if err := ReadJSONL(bytes.NewReader(data), &got); err != nil {
		t.Fatal(err)
	}
	if got.Text != "2 packets transmitted" {
		t.Fatalf("text = %q", got.Text)
	}
}
