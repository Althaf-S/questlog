package questlog

import (
	"encoding/json"
	"errors"
	"time"
)

type Kind string

const (
	KindJourneyStarted Kind = "journey_started"
	KindCheckpoint     Kind = "checkpoint"
	KindStepStarted    Kind = "step_started"
	KindStepFailed     Kind = "step_failed"
	KindStepCompleted  Kind = "step_completed"
	KindRespawn        Kind = "respawn"
	KindJourneyEnded   Kind = "journey_ended"
)

type JourneyStatus string

const (
	JourneySucceeded JourneyStatus = "succeeded"
	JourneyFailed    JourneyStatus = "failed"
	JourneyCanceled  JourneyStatus = "canceled"
)

type Row struct {
	Seq     int64           // Id of the row, used for reference to other rows. Cannot be zero.
	Time    time.Time       // Time of occurrence. Cannot be zero.
	Attempt int             // Try number of a step starting at 1. Can be zero if row isn't about a step like journey_started.
	Kind    Kind            // What type of action have just happened.
	Step    string          // Process being done, can be empty when no step is involved like journey_start. For a Checkpoint the step will be name of checkpoint.
	Ref     int64           // Reference to a Seq like a follow up step of a process. Can be zero if this step is not follow up for a previous row. Like step_failed needs to point to its step_started counter part. On respawn, the seq of its checkpoint"
	Payload json.RawMessage // Includes plan, budget, input and output data.
}

type JourneyStartPayload struct {
	Plan        string          `json:"plan"`
	Input       json.RawMessage `json:"input"`
	PlanVersion int             `json:"plan_version"`
}

type Checkpoint struct {
	Budget int `json:"budget"`
}

type StepCompleted struct {
	Output json.RawMessage `json:"output"`
}

type StepFailed struct {
	Error string `json:"error"`
}

type Respawn struct {
	Reason string `json:"reason"`
}

type JourneyEnded struct {
	Message string        `json:"message"`
	Status  JourneyStatus `json:"status"`
}

// ErrNonDeterminism happens during a replay when steps in journey and the step asked plan mismatches
var ErrNonDeterminism = errors.New("questlog: step asked by plan and journey step mismatch")

// ErrBudgetExhausted happens when the total number of respawn to checkpoint exhausted
var ErrBudgetExhausted = errors.New("questlog: total number for respawn to checkpoint exhausted")

// ErrJourneyEnded happens when system tries to continue on an already ended journey
var ErrJourneyEnded = errors.New("questlog: cannot continue with an already ended journey")
