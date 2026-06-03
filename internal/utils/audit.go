package utils

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

// WriteLog writes an entry to audit_logs.
// payload and moodleResp should be JSON-serialisable values (or nil).
func WriteLog(
	ctx context.Context,
	db *pgxpool.Pool,
	actorID, action, targetType, targetID string,
	payload, moodleResp interface{},
	ipAddress string,
) error {
	var payloadJSON, moodleJSON []byte
	var err error

	if payload != nil {
		payloadJSON, err = json.Marshal(payload)
		if err != nil {
			payloadJSON = nil
		}
	}
	if moodleResp != nil {
		moodleJSON, err = json.Marshal(moodleResp)
		if err != nil {
			moodleJSON = nil
		}
	}

	var actorPtr *string
	if actorID != "" {
		actorPtr = &actorID
	}
	var targetTypePtr *string
	if targetType != "" {
		targetTypePtr = &targetType
	}
	var targetIDPtr *string
	if targetID != "" {
		targetIDPtr = &targetID
	}
	var ipPtr *string
	if ipAddress != "" {
		ipPtr = &ipAddress
	}

	_, err = db.Exec(ctx, `
		INSERT INTO audit_logs (actor_id, action, target_type, target_id, payload, moodle_response, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, actorPtr, action, targetTypePtr, targetIDPtr, payloadJSON, moodleJSON, ipPtr)
	return err
}
