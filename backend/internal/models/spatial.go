package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type HallwayNode struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Building    string     `gorm:"type:varchar(100);not null;index" json:"building"`
	Floor       int        `gorm:"type:int;not null;index" json:"floor"`
	NodeType    string     `gorm:"type:varchar(50);not null" json:"node_type"`
	Label       string     `gorm:"type:varchar(100)" json:"label"`
	ReferenceID *uuid.UUID `gorm:"type:uuid;index" json:"reference_id,omitempty"`
	CoordX      float64    `gorm:"type:numeric(6,2);not null;default:0" json:"coord_x"`
	CoordY      float64    `gorm:"type:numeric(6,2);not null;default:0" json:"coord_y"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type HallwayEdge struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FromNodeID uuid.UUID `gorm:"type:uuid;not null;index;index:idx_hallway_edge_nodes,priority:1" json:"from_node_id"`
	ToNodeID   uuid.UUID `gorm:"type:uuid;not null;index;index:idx_hallway_edge_nodes,priority:2" json:"to_node_id"`
	Weight     float64   `gorm:"type:numeric(8,2);not null;default:1.0" json:"weight"`

	AuditBase
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
