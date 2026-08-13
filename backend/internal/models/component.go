package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Category struct {
	ID        uuid.UUID   `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Code      string      `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"` // CPU, GPU, RAM, MOTHERBOARD, PSU, CASE, COOLER, STORAGE
	NameTH    string      `gorm:"type:varchar(100);not null" json:"name_th"`
	NameEN    string      `gorm:"type:varchar(100);not null" json:"name_en"`
	Components []Component `gorm:"foreignKey:CategoryID" json:"components,omitempty"`
}

type Component struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CategoryID  uuid.UUID `gorm:"type:uuid;not null;index" json:"category_id"`
	Category    *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Brand       string    `gorm:"type:varchar(100);not null" json:"brand"`
	Price       float64   `gorm:"type:numeric(10,2);not null;default:0" json:"price"`
	Model3DURL  string    `gorm:"type:text" json:"model_3d_url"`
	Specs       string    `gorm:"type:jsonb;default:'{}'" json:"specs"` // Stored as JSON string
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}

func (c *Component) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return
}
