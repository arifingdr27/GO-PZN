package models

import "time"

type ModelWithoutDeletedat struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
