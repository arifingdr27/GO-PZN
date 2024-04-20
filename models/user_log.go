package models

type UserLog struct {
	ID        int    `gorm:"primary_key;column:id;auto_increment"`
	UserId    string `gorm:"column:user_id"`
	Action    string `gorm:"column:action"`
	CreatedAt int    `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt int    `gorm:"column:updated_at;autoCreateTime:milli;autoUpdateTime:milli"`
}
