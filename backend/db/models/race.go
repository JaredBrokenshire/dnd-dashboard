package models

type Race struct {
	ID   uint `gorm:"primary_key;auto_increment"`
	Name string

	CardDescription string

	CardBackgroundFileID uint
	CardBackground       *File `gorm:"foreignkey:CardBackgroundFileID"`

	Traits []*Trait `gorm:"many2many:race_traits"`
}
