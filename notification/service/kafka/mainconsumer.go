package kafka

import (
	"context"
	"encoding/json"
	"log"
	model "notification/models"
	"notification/service"

	"runtime/debug"
	"time"

	"github.com/segmentio/kafka-go"
)

type MainConsumer struct {
	reader      *kafka.Reader
	producer    *KafkaProducer
	service     *service.NotificationService
	retryTopic1 string
}

func NewMainConsumer(brokers []string, topic, groupID string, s *service.NotificationService, retry1 string) *MainConsumer {
	return &MainConsumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		producer:    NewKafkaProducer(brokers),
		service:     s,
		retryTopic1: retry1,
	}
}

func (c *MainConsumer) Start(ctx context.Context) {

	for {
		select {
		case <-ctx.Done():
			log.Println("🛑 stopping main consumer...")
			return
		default:
		}

		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Println("❌ main consumer read error:", err)
			continue
		}

		var event model.NotificationEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Println("❌ main unmarshal error:", err)
			continue
		}

		// Process the event
		err = c.service.Handle(event)
		if err != nil {
			// Wrap event in envelope for retry
			env := model.KafkaEnvelope{
				Event: event,
				RetryMeta: model.RetryMetadata{
					SourceTopic:  c.reader.Config().Topic,
					CurrentTopic: c.reader.Config().Topic,
					NextTopic:    c.retryTopic1,
					Attempt:      1,
					ConsumedAt:   time.Now(),
					ProducerAt:   time.Now(),
				},
				ErrorDetails: &model.ErrorDetail{
					ErrorMessage: err.Error(),
					ErrorType:    "processing_error",
					StackTrace:   string(debug.Stack()),
					ServiceName:  "notification-service",
					Timestamp:    time.Now(),
				},
			}

			body, _ := json.Marshal(&env)
			_ = c.producer.Produce(ctx, c.retryTopic1, msg.Key, body)

			log.Println("➡️ forwarded to retry-1:", err)
			continue
		}

		log.Println("✅ main processed:", event.EventID)
	}
}
