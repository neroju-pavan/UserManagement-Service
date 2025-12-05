package model

type KafkaEnvelope struct {
    Event        NotificationEvent `json:"event"`
    RetryMeta    RetryMetadata     `json:"retry_meta"`
    ErrorDetails *ErrorDetail      `json:"error_details,omitempty"`
}
