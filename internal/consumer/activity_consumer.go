package consumer

import (
	"context"
	"encoding/json"

	"github.com/RehanAthallahAzhar/tokohobby-analytics/internal/models"
	"github.com/RehanAthallahAzhar/tokohobby-analytics/internal/repository"
	"github.com/segmentio/kafka-go"
	log "github.com/sirupsen/logrus"
)

type ActivityConsumer struct {
	reader     *kafka.Reader
	repository *repository.ActivityRepository
}

func NewActivityConsumer(brokers []string, repo *repository.ActivityRepository) *ActivityConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,              // kafka address : ["kafka:29092"]
		Topic:       "user-activity",      // topic name : user-activity
		GroupID:     "analytics-consumer", // consumer group id : analytics-consumer
		MinBytes:    10e3,                 // 10KB
		MaxBytes:    10e6,                 // 10MB
		StartOffset: kafka.LastOffset,     // start offset : last offset
	})

	log.WithFields(log.Fields{
		"brokers": brokers,
		"topic":   "user-activity",
		"group":   "analytics-consumer",
	}).Info("Activity consumer initialized")

	return &ActivityConsumer{
		reader:     reader,
		repository: repo,
	}
}

func (c *ActivityConsumer) Start(ctx context.Context) error {
	log.Info("Starting activity consumer...")

	for {
		select {
		case <-ctx.Done():
			log.Info("Shutting down consumer...")
			return c.reader.Close()
		default:
			// read message from kafka
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				log.WithError(err).Error("Failed to fetch message")
				continue
			}
			// parse json
			if err := c.processMessage(ctx, msg); err != nil {
				log.WithError(err).Error("Failed to process message")
				// Don't commit offset on error - retry later
				continue
			}

			// Commit offset (bookmark sudah baca)
			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				log.WithError(err).Error("Failed to commit offset")
			}
		}
	}
}

func (c *ActivityConsumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var activity models.UserActivity
	if err := json.Unmarshal(msg.Value, &activity); err != nil {
		log.WithError(err).WithField("message", string(msg.Value)).Error("Failed to unmarshal message")
		return err
	}

	log.WithFields(log.Fields{
		"event_id":   activity.EventID,
		"event_type": activity.EventType,
		"user_id":    activity.UserID,
	}).Info("Processing activity event")

	return c.repository.SaveActivity(ctx, &activity)
}
