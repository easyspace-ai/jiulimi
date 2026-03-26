package client

import (
	"encoding/json"
	"testing"
)

func TestCreateThreadRequest_UnmarshalJSON_metadataObject(t *testing.T) {
	const raw = `{"metadata":{"title":"a","project_id":"p1"}}`
	var r CreateThreadRequest
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if r.Metadata["title"] != "a" || r.Metadata["project_id"] != "p1" {
		t.Fatalf("got %#v", r.Metadata)
	}
}

func TestCreateThreadRequest_UnmarshalJSON_metadataString(t *testing.T) {
	const raw = `{"metadata":"{\"title\":\"b\",\"session_id\":\"s1\"}"}`
	var r CreateThreadRequest
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if r.Metadata["title"] != "b" {
		t.Fatalf("got %#v", r.Metadata)
	}
}

func TestCreateThreadRequest_UnmarshalJSON_metadataMixedTypes(t *testing.T) {
	const raw = `{"metadata":{"title":"c","n":1,"ok":true,"extra":{"x":1}}}`
	var r CreateThreadRequest
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if r.Metadata["title"] != "c" || r.Metadata["n"] != "1" || r.Metadata["ok"] != "true" {
		t.Fatalf("got %#v", r.Metadata)
	}
	if r.Metadata["extra"] != `{"x":1}` {
		t.Fatalf("extra: %q", r.Metadata["extra"])
	}
}

// UI mistake: double-wrapping metadata still unmarshals (title lives under key "metadata" as JSON text).
func TestCreateThreadRequest_UnmarshalJSON_doubleWrappedMetadata(t *testing.T) {
	const raw = `{"metadata":{"metadata":{"title":"新会话"}}}`
	var r CreateThreadRequest
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		t.Fatal(err)
	}
	if r.Metadata["metadata"] != `{"title":"新会话"}` {
		t.Fatalf("got %#v", r.Metadata)
	}
}
