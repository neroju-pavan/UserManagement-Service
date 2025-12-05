package model

import "time"

type ErrorDetail struct {
	ErrorMessage string    `json:"error_message"`
	StackTrace   string    `json:"stack_trace,omitempty"`
	ErrorType    string    `json:"error_type"`
	ServiceName  string    `json:"service_name"`
	Timestamp    time.Time `json:"timestamp"`
}
