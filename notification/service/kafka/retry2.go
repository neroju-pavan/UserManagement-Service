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

type Retry2Consumer struct {
	reader   *kafka.Reader
	producer *KafkaProducer
	service  *service.NotificationService
	dlqTopic string
}

func NewRetry2Consumer(brokers []string, topic, groupID string, s *service.NotificationService, dlq string) *Retry2Consumer {
	return &Retry2Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		producer: NewKafkaProducer(brokers),
		service:  s,
		dlqTopic: dlq,
	}
}

func (c *Retry2Consumer) Start(ctx context.Context) {
	for {

		select {
		case <-ctx.Done():
			log.Println("🛑 stopping main consumer...")
			return
		default:
		}

		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Println("❌ retry2 read error:", err)
			continue
		}

		var env model.KafkaEnvelope
		if err := json.Unmarshal(msg.Value, &env); err != nil {
			log.Println("❌ retry2 unmarshal error:", err)
			continue
		}

		env.RetryMeta.SourceTopic = c.reader.Config().Topic
		env.RetryMeta.CurrentTopic = env.RetryMeta.SourceTopic
		env.RetryMeta.NextTopic = c.dlqTopic
		env.RetryMeta.ConsumedAt = time.Now()

		err = c.service.Handle(env.Event)
		if err != nil {
			env.RetryMeta.Attempt++
			env.ErrorDetails = &model.ErrorDetail{
				ErrorMessage: err.Error(),
				ErrorType:    "processing_error",
				StackTrace:   string(debug.Stack()),
				ServiceName:  "notification-service",
				Timestamp:    time.Now(),
			}
			env.RetryMeta.ProducerAt = time.Now()

			body, _ := json.Marshal(&env)
			_ = c.producer.Produce(ctx, c.dlqTopic, msg.Key, body)

			log.Println(" moved to DLQ:", env.Event.EventID)
			log.Println(env.ErrorDetails.ErrorMessage)
			log.Println(env)
			continue
		}

		log.Println("✅ retry2 processed:", env.Event.EventID)
	}
}
