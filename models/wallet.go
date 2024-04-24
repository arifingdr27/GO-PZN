package models

type Wallet struct {
	ModelWithoutDeletedat ModelWithoutDeletedat `gorm:"embedded"`
	UserId                string                `gorm:"column:user_id"`
	Balance               int                   `gorm:"column:balance"`
	// User                  *User                 `gorm:"foreignKey:user_id;references:id"`
}

func (w *Wallet) TableName() string {
	return "wallets"
}
