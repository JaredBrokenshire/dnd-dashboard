package models

type Trait struct {
	ID   uint `gorm:"primary_key;auto_increment"`
	Name string
}
