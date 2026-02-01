package repository

import (
	"context"
	"database/sql"

	"github.com/RehanAthallahAzhar/tokohobby-analytics/internal/models"
	log "github.com/sirupsen/logrus"
)

type ActivityRepository struct {
	db *sql.DB
}

func NewActivityRepository(db *sql.DB) *ActivityRepository {
	return &ActivityRepository{db: db}
}

func (r *ActivityRepository) SaveActivity(ctx context.Context, activity *models.UserActivity) error {
	metadataJSON, err := activity.MetadataJSON()
	if err != nil {
		return err
	}

	query := `
		INSERT INTO user_activities (event_id, event_type, user_id, session_id, timestamp, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (event_id) DO NOTHING
	`

	_, err = r.db.ExecContext(ctx, query,
		activity.EventID,
		activity.EventType,
		activity.UserID,
		activity.SessionID,
		activity.Timestamp,
		metadataJSON,
	)

	if err != nil {
		log.WithError(err).Error("Failed to save activity")
		return err
	}

	log.WithFields(log.Fields{
		"event_id":   activity.EventID,
		"event_type": activity.EventType,
	}).Debug("Activity saved successfully")

	return nil
}
