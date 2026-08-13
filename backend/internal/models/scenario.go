package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Scenario struct {
	ID                 uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	TitleTH            string    `gorm:"type:varchar(255);not null" json:"title_th"`
	TitleEN            string    `gorm:"type:varchar(255);not null" json:"title_en"`
	DescriptionTH      string    `gorm:"type:text" json:"description_th"`
	DescriptionEN      string    `gorm:"type:text" json:"description_en"`
	Budget             float64   `gorm:"type:numeric(10,2);not null;default:0" json:"budget"`
	TargetRequirements string    `gorm:"type:jsonb;default:'{}'" json:"target_requirements"`
	CreatedAt          time.Time `json:"created_at"`
}

type CareerProgress struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User          *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ScenarioID    uuid.UUID `gorm:"type:uuid;not null;index" json:"scenario_id"`
	Scenario      *Scenario `gorm:"foreignKey:ScenarioID" json:"scenario,omitempty"`
	IsCompleted   bool      `gorm:"default:false" json:"is_completed"`
	ScoreAchieved int       `gorm:"default:0" json:"score_achieved"`
	CompletedAt   time.Time `json:"completed_at"`
}

func (s *Scenario) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return
}

func (cp *CareerProgress) BeforeCreate(tx *gorm.DB) (err error) {
	if cp.ID == uuid.Nil {
		cp.ID = uuid.New()
	}
	return
}
