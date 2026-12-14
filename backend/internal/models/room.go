package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Room struct {
	ID               uuid.UUID    `gorm:"type:uuid;primaryKey" json:"id"`
	RoomCode         string       `gorm:"type:varchar(50);not null;index" json:"room_code"`
	Name             string       `gorm:"type:varchar(100);not null" json:"name"`
	Building         string       `gorm:"type:varchar(100);default:'Main Building';index" json:"building"`
	Floor            int          `gorm:"type:int;not null;default:1;index" json:"floor"`
	SatusehatLocUUID *string      `gorm:"type:varchar(255);index" json:"satusehat_loc_uuid,omitempty"`
	IsActive         bool         `gorm:"default:true;index" json:"is_active"`
	CoordX           float64      `gorm:"type:numeric(6,2);not null;default:0" json:"coord_x"`
	CoordY           float64      `gorm:"type:numeric(6,2);not null;default:0" json:"coord_y"`
	DirectionsNote   string       `gorm:"type:text;default:''" json:"directions_note"`
	NodeID           *uuid.UUID   `gorm:"type:uuid;index" json:"node_id,omitempty"`
	Node             *HallwayNode `gorm:"foreignKey:NodeID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"node,omitempty"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
