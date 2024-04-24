package models

import "time"

type User struct {
	ID          string    `gorm:"primary_key;column:id;autoIncrement"`
	Password    string    `gorm:"column:password"`
	Name        Name      `gorm:"embedded"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime;<-:create"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	Information string    `gorm:"-"`
	Wallet      Wallet    `gorm:"foreignKey:user_id;references:id"`
	Addresses   []Address `gorm:"foreignKey:user_id;references:id"`
	Product     []Product `gorm:"many2many:user_like_product;foreignKey:ID;joinForeignKey:user_id;References:ID;joinReferences:product_id"`
}
type UserAddress struct {
	ID          string    `gorm:"primary_key;column:id;autoIncrement"`
	Password    string    `gorm:"column:password"`
	Name        Name      `gorm:"embedded"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime;<-:create"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	Information string    `gorm:"-"`
	Wallet      Wallet    `gorm:"foreignKey:user_id;references:id"`
	Addresses   Address `gorm:"foreignKey:user_id;references:id"`
	Product     []Product `gorm:"many2many:user_like_product;foreignKey:ID;joinForeignKey:user_id;References:ID;joinReferences:product_id"`
}
func (p *UserAddress) TableName() string {
	return "users"
}
type UserWallet struct {
	ID          string    `gorm:"primary_key;column:id;autoIncrement"`
	Password    string    `gorm:"column:password"`
	Name        Name      `gorm:"embedded"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime;<-:create"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
	Information string    `gorm:"-"`
	Wallet      []Wallet  `gorm:"foreignKey:user_id;references:id"`
}

func (p *UserWallet) TableName() string {
	return "users"
}

type Name struct {
	FirstName  string `gorm:"column:first_name"`
	MiddleName string `gorm:"column:middle_name"`
	LastName   string `gorm:"column:last_name"`
}
