package model

import "time"

const (
	TokenTypeFile       = "file"
	TokenTypeCredential = "credential"

	TargetRegistry = "registry"
	TargetBrowser  = "browser"

	StatusArmed       = "armed"
	StatusCompromised = "compromised"
	StatusError       = "error"

	ActionCreated  = "created"
	ActionModified = "modified"
	ActionDeleted  = "deleted"
	ActionRead     = "read"
	ActionMissing  = "missing"
)

type Honeytoken struct {
	ID             int64
	Type           string
	Target         string
	Name           string
	Path           string
	ContentHash    string
	Password       string
	URL            string
	Login          string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Status         string
	LastCheckAt    *time.Time
	LastKnownMTime *time.Time
	LastKnownATime *time.Time
	Notes          string
}

type ActivationEvent struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Name      string    `json:"name"`
	Action    string    `json:"action"`
	Status    string    `json:"status"`
}

type CheckResult struct {
	Token   Honeytoken
	Action  string
	Changed bool
	Err     error
}
