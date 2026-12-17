package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserSecurityAnswer struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_question"`
	User         User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	QuestionID   string    `gorm:"size:64;not null;uniqueIndex:idx_user_question"`
	AnswerHash   string    `gorm:"size:255;not null"`
	CreatedAt    time.Time
}

func (a *UserSecurityAnswer) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}
