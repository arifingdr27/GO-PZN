package models

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Name string `gorm:"column:name"`
}

func (b *Book) TableName() string {
	return "Books"
}
