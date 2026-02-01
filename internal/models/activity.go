package models

import (
	"encoding/json"
	"time"
)

type EventType string

const (
	EventTypeLogin       EventType = "LOGIN"
	EventTypeLogout      EventType = "LOGOUT"
	EventTypePageView    EventType = "PAGE_VIEW"
	EventTypeProductView EventType = "PRODUCT_VIEW"
	EventTypeSearch      EventType = "SEARCH"
	EventTypeBlogRead    EventType = "BLOG_READ"
	EventTypeCartAdd     EventType = "CART_ADD"
	EventTypeCartRemove  EventType = "CART_REMOVE"
)

type UserActivity struct {
	EventID   string                 `json:"event_id"`
	EventType EventType              `json:"event_type"`
	UserID    *string                `json:"user_id,omitempty"`
	SessionID string                 `json:"session_id"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

func (ua *UserActivity) MetadataJSON() ([]byte, error) {
	if ua.Metadata == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(ua.Metadata)
}
