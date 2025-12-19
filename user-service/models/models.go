package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseTpuUser struct {
	UUID       uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid();column:uuid" json:"uuid"`
	FirstName  string    `gorm:"column:first_name;type:varchar(100)" json:"first_name"`
	LastName   string    `gorm:"column:last_name;type:varchar(100)" json:"last_name"`
	MiddleName string    `gorm:"column:middle_name;type:varchar(100)" json:"middle_name"`
	Login      string    `gorm:"uniqueIndex;column:login;type:varchar(10)" json:"login"`
	Email      string    `gorm:"uniqueIndex;column:email;type:varchar(200)" json:"email"`
}

type Student struct {
	UUID            uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid();column:uuid" json:"uuid"`
	BaseUserUUID    uuid.UUID `gorm:"not null;index;column:base_user_uuid" json:"base_user_uuid"`
	BaseUser        BaseTpuUser `gorm:"foreignKey:BaseUserUUID;references:UUID" json:"base_user,omitempty"`
	StudentIDNumber string    `gorm:"size:200;column:student_id_number" json:"student_id_number"`
	EducationTypeID uint32    `gorm:"not null;index;column:education_type_id" json:"education_type_id"`
	GroupID         uint64    `gorm:"not null;index;column:group_id" json:"group_id"`
	Group           Group     `gorm:"foreignKey:GroupID;references:ID" json:"group,omitempty"`
}

type Tutor struct {
	UUID               uuid.UUID   `gorm:"primaryKey;type:uuid;default:gen_random_uuid();column:uuid" json:"uuid"`
	BaseUserUUID       uuid.UUID   `gorm:"type:uuid;column:base_user_uuid;not null;index" json:"base_user_uuid"`
	BaseUser           BaseTpuUser `gorm:"foreignKey:BaseUserUUID;references:UUID" json:"base_user,omitempty"`
	PersonalWebsiteUrl string      `gorm:"type:varchar(350);column:personal_website_url" json:"personal_website_url"`
}

type Group struct {
	ID                  uint64 `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	TrainingDirectionID uint64 `gorm:"not null;index;column:training_direction_id" json:"training_direction_id"`
	Name                string `gorm:"type:varchar(20);column:name" json:"name"`
}

type Department struct {
	ID                  uint64            `gorm:"primaryKey;type:bigInt;autoIncrement;column:id" json:"id"`
	Name                string            `gorm:"type:varchar(200);column:name;uniqueIndex" json:"name"`
	EngineeringSchoolID uint32            `gorm:"column:engineering_school_id;not null;index" json:"engineering_school_id"`
	EngineeringSchool   EngineeringSchool `gorm:"foreignKey:EngineeringSchoolID;references:ID" json:"engineering_school,omitempty"`
}

type EngineeringSchool struct {
	ID   uint32 `gorm:"primaryKey;type:integer;autoIncrement;column:id" json:"id"`
	Name string `gorm:"type:varchar(200);column:name;uniqueIndex" json:"name"`
}

func (b BaseTpuUser) TableName() string {
	return "base_tpu_users"
}

func (s Student) TableName() string {
	return "students"
}

func (t Tutor) TableName() string {
	return "tutors"
}

func (g Group) TableName() string {
	return "groups"
}

func (d Department) TableName() string {
	return "departments"
}

func (e EngineeringSchool) TableName() string {
	return "engineering_schools"
}

func MigrateAll(db *gorm.DB) error {
	return db.AutoMigrate(
		&BaseTpuUser{},
		&EngineeringSchool{},
		&Department{},
		&Group{},
		&Student{},
		&Tutor{},
	)
}
