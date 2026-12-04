package entity

import "time"

const (
	UserActive    UserStatus = "active"
	UserSuspended UserStatus = "suspended"
)

type UserStatus string

type User struct {
	ID        int64      `gorm:"primaryKey;autoIncrement"`
	Name      string     `gorm:"size:100;not null"`
	Email     string     `gorm:"size:254;not null;uniqueIndex:uidx_users_email"`
	Status    UserStatus `gorm:"size:16;not null;check:chk_users_status,status IN ('active','suspended')"`
	CreatedAt time.Time  `gorm:"not null;precision:3"`
	UpdatedAt time.Time  `gorm:"not null;precision:3"`
}
