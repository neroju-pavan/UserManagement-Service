package model

import "time"

type RetryMetadata struct {
	Attempt      int       `json:"attempt"`
	MaxAttempts  int       `json:"max_attempts"`
	SourceTopic  string    `json:"source_topic"`
	CurrentTopic string    `json:"current_topic"`
	NextTopic    string    `json:"next_topic,omitempty"`
	ConsumedAt   time.Time `json:"consumed_at"`
	ProducerAt   time.Time `json:"producer_at"`
}
