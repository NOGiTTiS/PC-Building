package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SavedBuild struct {
	ID                       uuid.UUID        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID                   uuid.UUID        `gorm:"type:uuid;not null;index" json:"user_id"`
	User                     *User            `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BuildName                string           `gorm:"type:varchar(255);not null" json:"build_name"`
	TotalPrice               float64          `gorm:"type:numeric(10,2);default:0" json:"total_price"`
	CalculatedWattage        int              `gorm:"default:0" json:"calculated_wattage"`
	EstimatedBenchmarkScore  int              `gorm:"default:0" json:"estimated_benchmark_score"`
	CompatibilityStatus      string           `gorm:"type:jsonb;default:'{}'" json:"compatibility_status"`
	CreatedAt                time.Time        `json:"created_at"`
	BuildComponents          []BuildComponent `gorm:"foreignKey:SavedBuildID" json:"build_components,omitempty"`
}

type BuildComponent struct {
	ID                   uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	SavedBuildID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"saved_build_id"`
	ComponentID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"component_id"`
	Component            *Component `gorm:"foreignKey:ComponentID" json:"component,omitempty"`
	SlotIdentifier       string     `gorm:"type:varchar(100)" json:"slot_identifier"`
	TransformationMatrix string     `gorm:"type:jsonb;default:'{}'" json:"transformation_matrix"`
}

func (sb *SavedBuild) BeforeCreate(tx *gorm.DB) (err error) {
	if sb.ID == uuid.Nil {
		sb.ID = uuid.New()
	}
	return
}

func (bc *BuildComponent) BeforeCreate(tx *gorm.DB) (err error) {
	if bc.ID == uuid.Nil {
		bc.ID = uuid.New()
	}
	return
}
