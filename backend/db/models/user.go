package models

import "time"

type User struct {
	ID       uint `gorm:"primary_key;auto_increment"`
	Username string
	Password string

	Roles []*Role `gorm:"many2many:user_roles"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
