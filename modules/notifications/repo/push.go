package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Nexus-Labs-254/Tabibu-Server/modules/notifications/models"
)

func (r *Repo) GetPushTokensByPersonID(ctx context.Context, personID string) ([]models.PushNotificationData, error) {
	var tokens []models.PushNotificationData
	if err := r.db.ORM.WithContext(ctx).Where("person_id = ?", personID).Find(&tokens).Error; err != nil {
		return nil, fmt.Errorf("notifications: get push tokens: %w", err)
	}
	return tokens, nil
}

func (r *Repo) UpsertPushToken(ctx context.Context, data models.PushNotificationData) error {
	if data.Provider == "" {
		data.Provider = "expo"
	}

	if data.DeviceID != "" {
		var existing models.PushNotificationData
		err := r.db.ORM.WithContext(ctx).
			Where("person_id = ? AND device_id = ?", data.PersonID, data.DeviceID).
			First(&existing).Error

		if err == nil {
			return r.db.ORM.WithContext(ctx).Model(&existing).Updates(map[string]any{
				"push_token":  data.PushToken,
				"device_name": data.DeviceName,
				"provider":    data.Provider,
			}).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("notifications: upsert push token: %w", err)
		}
	}

	data.ID = uuid.New().String()
	return r.db.ORM.WithContext(ctx).Create(&data).Error
}
