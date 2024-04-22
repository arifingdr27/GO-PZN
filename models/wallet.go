package models

type Wallet struct {
	ModelWithoutDeletedat ModelWithoutDeletedat `gorm:"embedded"`
	UserId                string                `gorm:"column:user_id"`
	Balance               int                   `gorm:"column:balance"`
}

func (w *Wallet) TableName() string {
	return "wallets"
}
