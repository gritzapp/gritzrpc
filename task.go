package gritzrpc

import "time"

// The JSON of Task, Event and Link uses lowerCamelCase field names, 64-bit
// integers as strings, timestamps as RFC 3339 strings, and omits zero values.
//
// Decoding ignores fields it doesn't know. New fields and event kinds don't
// change ProtocolVersion.

// Task is the task a run belongs to.
type Task struct {
	ID   int64  `json:"id,omitempty,string"`
	Name string `json:"name,omitempty"`
	// URL is the task's page in the gritz UI.
	URL string `json:"url,omitempty"`
	// Variables are the task's variables, by name.
	Variables map[string]string `json:"variables,omitempty"`
}

// Event is an event of the task.
//
// Its kind is the one payload field that is set. An event with neither is of
// a kind this package doesn't know, and an agent should skip it.
type Event struct {
	ID        int64     `json:"id,omitempty,string"`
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
	Relevance string `json:"relevance,omitempty"`
	// URL is the canonical URL of the resource.
	URL   string `json:"url,omitempty"`
	Title string `json:"title,omitempty"`
	// Kind is the link kind of the task's agent the link was created with.
	Kind string `json:"kind,omitempty"`
}
