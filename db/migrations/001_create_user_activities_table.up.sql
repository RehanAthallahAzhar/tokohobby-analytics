CREATE TABLE IF NOT EXISTS user_activities (
    id BIGSERIAL PRIMARY KEY,
    event_id UUID NOT NULL UNIQUE,
    event_type VARCHAR(50) NOT NULL,
    user_id VARCHAR(255),
    session_id VARCHAR(255) NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_user_id ON user_activities(user_id);
CREATE INDEX IF NOT EXISTS idx_event_type ON user_activities(event_type);
CREATE INDEX IF NOT EXISTS idx_timestamp ON user_activities(timestamp);
CREATE INDEX IF NOT EXISTS idx_session_id ON user_activities(session_id);

COMMENT ON TABLE user_activities IS 'Stores all user activity events from Kafka stream';
COMMENT ON COLUMN user_activities.event_id IS 'UUID from Kafka event for idempotency';
COMMENT ON COLUMN user_activities.event_type IS 'Type of event: LOGIN, PRODUCT_VIEW, SEARCH, etc';
COMMENT ON COLUMN user_activities.user_id IS 'User ID if authenticated, null otherwise';
COMMENT ON COLUMN user_activities.session_id IS 'Session ID for tracking anonymous users';
COMMENT ON COLUMN user_activities.metadata IS 'Additional event data as JSON';
