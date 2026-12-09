package gritzrpc

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// The JSON of Task, Event and Link is the standard JSON mapping of protocol
// buffers that gritz's API uses: lowerCamelCase field names, 64-bit integers
// as strings, timestamps as RFC 3339 strings, durations as strings such as
// "3600s", enums as their value's name, and zero values omitted.
//
// Decoding ignores fields it doesn't know. New fields and event kinds don't
// change ProtocolVersion.

// TaskStatus is a task's status.
type TaskStatus string

// Task statuses.
const (
	TaskStatusPending    TaskStatus = "PENDING"
	TaskStatusRunning    TaskStatus = "RUNNING"
	TaskStatusRestarting TaskStatus = "RESTARTING"
	TaskStatusCancelling TaskStatus = "CANCELLING"
	TaskStatusCompleted  TaskStatus = "COMPLETED"
	TaskStatusFailed     TaskStatus = "FAILED"
	TaskStatusCancelled  TaskStatus = "CANCELLED"
	TaskStatusDraft      TaskStatus = "DRAFT"
)

// TaskCommand is the command pending on a task.
type TaskCommand string

// Task commands.
const (
	TaskCommandRestart TaskCommand = "RESTART"
	TaskCommandStop    TaskCommand = "STOP"
	TaskCommandStart   TaskCommand = "START"
	TaskCommandReset   TaskCommand = "RESET"
)

// Task is the task a run belongs to.
type Task struct {
	ID        int64  `json:"id,omitempty,string"`
	Name      string `json:"name,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	// Runner is the ID of the runner that handles the task.
	Runner    string      `json:"runner,omitempty"`
	Status    TaskStatus  `json:"status,omitempty"`
	CreatedAt time.Time   `json:"createdAt,omitzero"`
	UpdatedAt time.Time   `json:"updatedAt,omitzero"`
	Command   TaskCommand `json:"command,omitempty"`
	// Version is the task's current run: 0 before it first starts, then 1,
	// and one more for each new run.
	Version  int64        `json:"version,omitempty,string"`
	Actions  *TaskActions `json:"actions,omitempty"`
	Archived bool         `json:"archived,omitempty"`
	// URL is the task's page in the gritz UI.
	URL string `json:"url,omitempty"`
	// AutoArchive is how long the task stays in a terminal status before it
	// is archived. Zero never archives it, a negative value archives it as
	// soon as it reaches a terminal status.
	AutoArchive Duration `json:"autoArchive,omitzero"`
	// ShellSession is the shell session the task's sandbox serves instead of
	// running the agent; empty for an ordinary run.
	ShellSession string `json:"shellSession,omitempty"`
	// BadgeURL is the image URL of the task's badge.
	BadgeURL string `json:"badgeUrl,omitempty"`
	// Variables are the task's variables, by name.
	Variables map[string]string `json:"variables,omitempty"`
	// AgentID is the gritz agent the task belongs to.
	AgentID int64 `json:"agentId,omitempty,string"`
	// Features are the task's features, in the order they merge.
	Features []string `json:"features,omitempty"`
}

// TaskActions are the actions the task's current state allows.
type TaskActions struct {
	Archive   bool `json:"archive,omitempty"`
	Cancel    bool `json:"cancel,omitempty"`
	Restart   bool `json:"restart,omitempty"`
	Start     bool `json:"start,omitempty"`
	Unarchive bool `json:"unarchive,omitempty"`
	Reset     bool `json:"reset,omitempty"`
}

// Event is an event of the task.
//
// Its kind is the one payload field that is set. An event with neither is of
// a kind this package doesn't know, and an agent should skip it.
type Event struct {
	ID        int64     `json:"id,omitempty,string"`
	TaskID    int64     `json:"taskId,omitempty,string"`
	Wake      bool      `json:"wake,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitzero"`

	External *ExternalPayload `json:"external,omitempty"`
	Message  *MessagePayload  `json:"message,omitempty"`
}

// ExternalPayload is an event from an integration, such as a review comment on
// a pull request the task subscribed to.
type ExternalPayload struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
	Data        string `json:"data,omitempty"`
	// Details is extra context defined by the event's source.
	Details map[string]string `json:"details,omitempty"`
	// Source is where the event came from, such as "github" or "jira".
	Source string `json:"source,omitempty"`
	// Type is the event's type within its source, such as
	// "pull_request_review_comment".
	Type string `json:"type,omitempty"`
}

// MessagePayload is text written to the task.
type MessagePayload struct {
	Text  string `json:"text,omitempty"`
	Actor *Actor `json:"actor,omitempty"`
}

// Actor identifies who wrote a message.
type Actor struct {
	// Kind is one of "user", "router", "runner" or "task".
	Kind string `json:"kind,omitempty"`
	// Name is the user's name for a user actor; empty otherwise.
	Name string `json:"name,omitempty"`
}

// Link is a link of the task to an external resource.
type Link struct {
	ID        int64  `json:"id,omitempty,string"`
	TaskID    int64  `json:"taskId,omitempty,string"`
	Relevance string `json:"relevance,omitempty"`
	// URL is the canonical URL of the resource.
	URL       string    `json:"url,omitempty"`
	Title     string    `json:"title,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// Kind is the link kind of the task's agent the link was created with.
	Kind string `json:"kind,omitempty"`
	// Claim is the claim the link holds on its URL; empty for none.
	Claim string `json:"claim,omitempty"`
	// DisabledAt is when the link was disabled; zero while it is enabled.
	DisabledAt time.Time `json:"disabledAt,omitzero"`
}

// Duration is a time.Duration encoded as a JSON string of seconds with an "s"
// suffix, such as "3600s" or "1.5s".
type Duration time.Duration

// MarshalJSON encodes d with 0, 3, 6 or 9 fractional digits.
func (d Duration) MarshalJSON() ([]byte, error) {
	n := int64(d)
	sign := ""
	if n < 0 {
		sign = "-"
	}
	secs := n / int64(time.Second)
	nanos := n % int64(time.Second)
	if secs < 0 {
		secs = -secs
	}
	if nanos < 0 {
		nanos = -nanos
	}
	s := fmt.Sprintf("%s%d", sign, secs)
	switch {
	case nanos == 0:
	case nanos%1e6 == 0:
		s += fmt.Sprintf(".%03d", nanos/1e6)
	case nanos%1e3 == 0:
		s += fmt.Sprintf(".%06d", nanos/1e3)
	default:
		s += fmt.Sprintf(".%09d", nanos)
	}
	return json.Marshal(s + "s")
}

// UnmarshalJSON decodes a string such as "3600s".
func (d *Duration) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	num, ok := strings.CutSuffix(s, "s")
	if !ok || num == "" || strings.ContainsFunc(num, func(r rune) bool {
		return (r < '0' || r > '9') && r != '.' && r != '-'
	}) {
		return fmt.Errorf("invalid duration %q: want seconds such as \"3600s\"", s)
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", s, err)
	}
	*d = Duration(v)
	return nil
}
