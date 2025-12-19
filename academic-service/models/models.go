package models

import (
	"gorm.io/gorm"
)

type Subject struct {
	ID   uint64 `gorm:"primaryKey;type:bigInt;autoIncrement;column:id" json:"id"`
	Name string `gorm:"type:varchar(200);column:name;index" json:"name"`
}

type Specialization struct {
	ID                  uint64            `gorm:"primaryKey;column:id" json:"id"`
	Name                string            `gorm:"type:varchar(200);column:name" json:"name"`
	TrainingDirectionID uint64            `gorm:"not null;index;column:training_direction_id" json:"training_direction_id"`
	TrainingDirection   TrainingDirection `gorm:"foreignKey:TrainingDirectionID;references:ID" json:"training_direction,omitempty"`
}

type TrainingDirection struct {
	ID                   uint64             `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Name                 string             `gorm:"type:varchar(200);column:name" json:"name"`
	Duration             uint16             `gorm:"column:duration" json:"duration"`
	QualificationLevelID uint16             `gorm:"type:smallInt;not null;index;column:qualification_level_id" json:"qualification_level_id"`
	QualificationLevel   QualificationLevel `gorm:"foreignKey:QualificationLevelID;references:ID" json:"qualification_level,omitempty"`
}

type RelationType struct {
	ID   uint16 `gorm:"type:smallInt;primaryKey;column:id;autoIncrement" json:"id"`
	Code string `gorm:"uniqueIndex;column:code;type:varchar(20)" json:"code"`
	Name string `gorm:"uniqueIndex;type:varchar(200);column:name" json:"name"`
}

type QualificationLevel struct {
	ID   uint16 `gorm:"type:smallInt;primaryKey;type:smallInt;autoIncrement;column:id" json:"id"`
	Name string `gorm:"type:varchar(200);column:name;uniqueIndex" json:"name"`
}

type EducationType struct {
	ID   uint16 `gorm:"primaryKey;type:smallInt;autoIncrement;column:id" json:"id"`
	Name string `gorm:"type:varchar(200);column:name;uniqueIndex" json:"name"`
}

type SubjectSpecializationRelation struct {
	ID                uint64         `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	SubjectID         uint64         `gorm:"not null;index;column:subject_id" json:"subject_id"`
	SpecializationID  uint64         `gorm:"not null;index;column:specialization_id" json:"specialization_id"`
	RelationTypeID    uint16         `gorm:"type:smallInt;not null;column:relation_type_id" json:"relation_type_id"`
	Semester          uint16         `gorm:"type:smallInt;column:semester" json:"semester"`
	Credits           uint16         `gorm:"type:smallInt;column:credits" json:"credits"`
	Subject           Subject        `gorm:"foreignKey:SubjectID;references:ID" json:"subject,omitempty"`
	Specialization    Specialization `gorm:"foreignKey:SpecializationID;references:ID" json:"specialization,omitempty"`
	RelationType      RelationType   `gorm:"foreignKey:RelationTypeID;references:ID" json:"relation_type,omitempty"`
}

func (s Subject) TableName() string {
	return "subjects"
}

func (s Specialization) TableName() string {
	return "specializations"
}

func (t TrainingDirection) TableName() string {
	return "training_directions"
}

func (r RelationType) TableName() string {
	return "relation_types"
}

func (q QualificationLevel) TableName() string {
	return "qualification_levels"
}

func (e EducationType) TableName() string {
	return "education_types"
}

func (s SubjectSpecializationRelation) TableName() string {
	return "subject_specialization_relations"
}

func MigrateAll(db *gorm.DB) error {
	return db.AutoMigrate(
		&QualificationLevel{},
		&EducationType{},
		&TrainingDirection{},
		&Specialization{},
		&Subject{},
		&RelationType{},
		&SubjectSpecializationRelation{},
	)
}
