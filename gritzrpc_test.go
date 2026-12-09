package gritzrpc

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

var createdAt = time.Date(2026, 11, 2, 19, 50, 0, 0, time.UTC)

// startParams and startParamsJSON are the same run/start params, the JSON as
// gritz sends it.
var startParams = StartParams{
	ProtocolVersion: ProtocolVersion,
	Cwd:             "/workspace",
	Task: &Task{
		ID: 2283, Name: "Ship the release", Workspace: "mastra", Status: TaskStatusRunning,
		CreatedAt: createdAt, Version: 1, AgentID: 7, AutoArchive: Duration(time.Hour),
		Actions: &TaskActions{Cancel: true, Restart: true},
		URL:     "https://gritz.dev/ui/tasks/2283?org=12",
	},
	Events: []Event{
		{
			ID: 9101, TaskID: 2283, Wake: true, CreatedAt: createdAt,
			Message: &MessagePayload{Text: "Open a PR that bumps the version.", Actor: &Actor{Kind: "user", Name: "Ada"}},
		},
		{
			ID: 9120, TaskID: 2283, Wake: true, CreatedAt: createdAt.Add(41 * time.Minute),
			External: &ExternalPayload{
				Description: "review comment",
				URL:         "https://github.com/acme/app/pull/14#discussion_r1",
				Source:      "github",
				Type:        "pull_request_review_comment",
				Details:     map[string]string{"path": "main.go", "line": "12"},
			},
		},
	},
	Links: []Link{{
		ID: 881, TaskID: 2283, Relevance: "Issue", URL: "https://github.com/acme/app/issues/12",
		Kind: "github.issue", Claim: "owner", CreatedAt: createdAt,
	}},
	McpServers: map[string]McpServer{
		"gritz":  {Type: "stdio", Command: "/gritz/bin/gritz", Args: []string{"tool", "agent-mcp"}},
		"github": {Type: "http", URL: "https://api.githubcopilot.com/mcp/"},
	},
}

const startParamsJSON = `{
  "protocolVersion": 1,
  "resume": false,
  "cwd": "/workspace",
  "task": {"id":"2283","name":"Ship the release","workspace":"mastra","status":"RUNNING",
           "createdAt":"2026-11-02T19:50:00Z","version":"1","actions":{"cancel":true,"restart":true},
           "url":"https://gritz.dev/ui/tasks/2283?org=12","autoArchive":"3600s","agentId":"7"},
  "events": [
    {"id":"9101","taskId":"2283","wake":true,"createdAt":"2026-11-02T19:50:00Z",
     "message":{"text":"Open a PR that bumps the version.","actor":{"kind":"user","name":"Ada"}}},
    {"id":"9120","taskId":"2283","wake":true,"createdAt":"2026-11-02T20:31:00Z",
     "external":{"description":"review comment","url":"https://github.com/acme/app/pull/14#discussion_r1",
                 "details":{"line":"12","path":"main.go"},"source":"github","type":"pull_request_review_comment"}}
  ],
  "links": [
    {"id":"881","taskId":"2283","relevance":"Issue","url":"https://github.com/acme/app/issues/12",
     "createdAt":"2026-11-02T19:50:00Z","kind":"github.issue","claim":"owner"}
  ],
  "mcpServers": {
    "github": {"type":"http","url":"https://api.githubcopilot.com/mcp/"},
    "gritz": {"type":"stdio","command":"/gritz/bin/gritz","args":["tool","agent-mcp"]}
  }
}`

func compact(t *testing.T, s string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(s)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestStartParamsGolden(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(startParams)
	if err != nil {
		t.Fatal(err)
	}

	if want := compact(t, startParamsJSON); !bytes.Equal(got, want) {
		t.Errorf("marshal:\n got %s\nwant %s", got, want)
	}
}

func TestStartParamsRoundTrip(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(startParams)
	if err != nil {
		t.Fatal(err)
	}
	var got StartParams
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(data, []byte("\n")) {
		t.Errorf("encoding spans lines: %s", data)
	}
	if !reflect.DeepEqual(got, startParams) {
		t.Errorf("round trip:\n got %+v\nwant %+v", got, startParams)
	}
}

func TestStartParamsEmptyEvents(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(StartParams{ProtocolVersion: ProtocolVersion, Resume: true})
	if err != nil {
		t.Fatal(err)
	}

	if want := `{"protocolVersion":1,"resume":true,"events":[]}`; string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestStartParamsUnmarshalIgnoresUnknown(t *testing.T) {
	t.Parallel()
	// An unknown field, an event of an unknown kind, and fractional
	// timestamps and durations.
	data := `{"protocolVersion":1,"resume":true,"future":{"x":1},
	  "task":{"id":"5","createdAt":"2026-11-02T20:31:00.000000500Z","autoArchive":"-5400.001s","later":true},
	  "events":[{"id":"6","taskId":"5","lifecycle":{"kind":"LIFECYCLE_KIND_CREATED"}}]}`

	var got StartParams
	if err := json.Unmarshal([]byte(data), &got); err != nil {
		t.Fatal(err)
	}

	want := StartParams{
		ProtocolVersion: 1,
		Resume:          true,
		Task: &Task{
			ID:          5,
			CreatedAt:   time.Date(2026, 11, 2, 20, 31, 0, 500, time.UTC),
			AutoArchive: Duration(-(5400*time.Second + time.Millisecond)),
		},
		Events: []Event{{ID: 6, TaskID: 5}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDuration(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		d    time.Duration
		json string
	}{
		{0, `"0s"`},
		{time.Hour, `"3600s"`},
		{1500 * time.Millisecond, `"1.500s"`},
		{-time.Microsecond, `"-0.000001s"`},
		{-(5400*time.Second + 1), `"-5400.000000001s"`},
	} {
		got, err := json.Marshal(Duration(tc.d))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tc.json {
			t.Errorf("marshal %v: got %s, want %s", tc.d, got, tc.json)
		}
		var back Duration
		if err := json.Unmarshal(got, &back); err != nil {
			t.Fatal(err)
		}
		if time.Duration(back) != tc.d {
			t.Errorf("unmarshal %s: got %v, want %v", got, time.Duration(back), tc.d)
		}
	}
	for _, bad := range []string{`"5ms"`, `"1h"`, `"s"`, `3600`} {
		var d Duration
		if err := json.Unmarshal([]byte(bad), &d); err == nil {
			t.Errorf("unmarshal %s: got %v, want an error", bad, time.Duration(d))
		}
	}
}

func TestMessageError(t *testing.T) {
	t.Parallel()
	data := `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"step deploy failed","data":{"step":"deploy"}}}`

	var msg Message
	if err := json.Unmarshal([]byte(data), &msg); err != nil {
		t.Fatal(err)
	}

	if msg.ID == nil || *msg.ID != 1 {
		t.Errorf("id: got %v, want 1", msg.ID)
	}
	if got, want := msg.Error.Error(), "step deploy failed (code -32001)"; got != want {
		t.Errorf("error: got %q, want %q", got, want)
	}
}
