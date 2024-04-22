package models

type Address struct {
	ModelWithoutDeletedat ModelWithoutDeletedat `gorm:"embedded"`
	UserId                string                `gorm:"column:user_id"`
	Address               string                `gorm:"column:address"`
	User                  User                  `gorm:"foreignKey:user_id;references:id"`
}

func (a *Address) TableName() string {
	return "addresses"
}
