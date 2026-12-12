package database

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type StateValue struct {
	Key   string `gorm:"primaryKey,<-:create"`
	Value string `gorm:"<-"`
}

func (StateValue) TableName() string {
	return "app_state"
}

func (s *Store) GetAllStateValues(ctx context.Context) ([]StateValue, error) {
	var settings []StateValue
	if err := s.db.WithContext(ctx).Find(&settings).Error; err != nil {
		return nil, err
	}
	return settings, nil
}

func (s *Store) StoreStateValue(ctx context.Context, sv StateValue) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing StateValue
		err := tx.First(&existing, "key = ?", sv.Key).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&sv).Error
		}
		if err != nil {
			return err
		}

		return tx.Model(&existing).Update("value", sv.Value).Error
	})
	return err
}
