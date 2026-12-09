// Package gritzrpc defines the wire types of gritzrpc, the newline-delimited
// JSON-RPC 2.0 protocol gritz speaks to a custom agent over its stdio.
//
// gritz writes one run/start request to the agent's stdin and may later send a
// run/cancel notification. The agent writes log notifications and its
// run/start response to stdout, one compact JSON object per line.
//
// The protocol is specified at https://docs.gritz.dev/reference/gritzrpc/.
package gritzrpc

import (
	"encoding/json"
	"fmt"
)

// ProtocolVersion is the version sent in every run/start.
const ProtocolVersion = 1

// Method names.
const (
	// MethodRunStart starts the run; its response ends it.
	MethodRunStart = "run/start"
	// MethodRunCancel asks the agent to stop gracefully.
	MethodRunCancel = "run/cancel"
	// MethodLog carries one log line from the agent.
	MethodLog = "log"
)

// Error codes.
const (
	// CodeUnsupportedVersion is returned by an agent that cannot speak ProtocolVersion.
	CodeUnsupportedVersion = -32000
	// CodeMethodNotFound is returned by gritz for any request from the agent.
	CodeMethodNotFound = -32601
)

// Message is one JSON-RPC 2.0 request, notification or response.
type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Error is a JSON-RPC error object.
type Error struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Error formats the error as "<message> (code <code>)".
func (e *Error) Error() string {
	return fmt.Sprintf("%s (code %d)", e.Message, e.Code)
}

// StartParams are the params of run/start.
type StartParams struct {
	// ProtocolVersion is the protocol's version, ProtocolVersion.
	ProtocolVersion int `json:"protocolVersion"`
	// Resume is true once a run of the task has succeeded since its sandbox
	// was created or last reset.
	Resume bool `json:"resume"`
	// Cwd is the agent's working directory.
	Cwd string `json:"cwd,omitempty"`
	// Task is the task the run belongs to.
	Task *Task `json:"task,omitempty"`
	// Events are the events the run is for, oldest first. Always sent, as an
	// empty array on a run with nothing new.
	Events []Event `json:"events"`
	// Links are the task's links. Sent only while Resume is false, and
	// omitted when the task has none.
	Links []Link `json:"links,omitempty"`
	// McpServers are the agent's MCP servers by name.
	McpServers map[string]McpServer `json:"mcpServers,omitempty"`
}

// MarshalJSON encodes a nil Events as an empty array, which the protocol
// requires.
func (p StartParams) MarshalJSON() ([]byte, error) {
	type plain StartParams
	if p.Events == nil {
		p.Events = []Event{}
	}
	return json.Marshal(plain(p))
}

// McpServer is an MCP server config as sent in run/start.
type McpServer struct {
	Type    string            `json:"type"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// LogParams are the params of log.
type LogParams struct {
	Level string         `json:"level,omitempty"`
	Msg   string         `json:"msg"`
	Attrs map[string]any `json:"attrs,omitempty"`
}
