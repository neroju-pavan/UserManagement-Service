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

type Retry1Consumer struct {
	reader      *kafka.Reader
	producer    *KafkaProducer
	service     *service.NotificationService
	retryTopic2 string
}

func NewRetry1Consumer(brokers []string, topic, groupID string, s *service.NotificationService, retry2 string) *Retry1Consumer {
	return &Retry1Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		producer:    NewKafkaProducer(brokers),
		service:     s,
		retryTopic2: retry2,
	}
}

func (c *Retry1Consumer) Start(ctx context.Context) {
	for {

		select {
		case <-ctx.Done():
			log.Println("🛑 stopping main consumer...")
			return
		default:
		}

		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			log.Println("❌ retry1 read error:", err)
			continue
		}

		var env model.KafkaEnvelope
		if err := json.Unmarshal(msg.Value, &env); err != nil {
			log.Println("❌ retry1 unmarshal error:", err)
			continue
		}

		env.RetryMeta.SourceTopic = c.reader.Config().Topic
		env.RetryMeta.CurrentTopic = env.RetryMeta.SourceTopic
		env.RetryMeta.NextTopic = c.retryTopic2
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
			_ = c.producer.Produce(ctx, c.retryTopic2, msg.Key, body)

			log.Println("➡️ retry1 → retry2:", err)
			continue
		}

		log.Println("✅ retry1 processed:", env.Event.EventID)
	}
}
