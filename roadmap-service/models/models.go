package models

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Roadmap struct {
	ID               uint64         `gorm:"primaryKey;column:id;autoIncrement" json:"id"`
	SpecializationID uint64         `gorm:"not null;index;column:specialization_id" json:"specialization_id"`
	Title            string         `gorm:"type:varchar(200);column:title" json:"title"`
	Description      string         `gorm:"type:text;column:description" json:"description"`
	Version          int            `gorm:"default:1;column:version" json:"version"`
	IsPublished      bool           `gorm:"default:false;column:is_published" json:"is_published"`
	Nodes            []RoadmapNode  `gorm:"foreignKey:RoadmapID" json:"nodes,omitempty"`
}

type RoadmapNode struct {
	ID        uint64         `gorm:"primaryKey;column:id;autoIncrement" json:"id"`
	JSONData  datatypes.JSON `gorm:"type:jsonb;column:jsondata" json:"json_data"`
	RoadmapID uint64         `gorm:"not null;index;column:roadmap_id" json:"roadmap_id"`
}

func (r Roadmap) TableName() string {
	return "roadmaps"
}

func (n RoadmapNode) TableName() string {
	return "roadmap_nodes"
}

func MigrateAll(db *gorm.DB) error {
	return db.AutoMigrate(
		&Roadmap{},
		&RoadmapNode{},
	)
}
