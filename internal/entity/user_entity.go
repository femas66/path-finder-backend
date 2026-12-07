package entity

import "time"

const (
	RoleAdmin      = "admin"
	RoleMitra      = "mitra"
	RoleMahasiswa  = "mahasiswa"
)

type User struct {
	ID                 string    `gorm:"column:id;primaryKey"`
	NIM                string    `gorm:"column:nim;index"`
	Name               string    `gorm:"column:name;not null"`
	Email              string    `gorm:"column:email;unique;not null"`
	Password           string    `gorm:"column:password;not null"`
	Role               string    `gorm:"column:role;not null;default:'mahasiswa'"`
	ProfilePicture     string    `gorm:"column:profile_picture"`
	Location           string    `gorm:"column:location"`
	Address            string    `gorm:"column:address;type:text"`
	Industry           string    `gorm:"column:industry;type:varchar(150)"`
	Description        string    `gorm:"column:description;type:text"`
	Phone              string    `gorm:"column:phone;type:varchar(30)"`
	Website            string    `gorm:"column:website;type:varchar(255)"`
	IsProfileCompleted bool      `gorm:"column:is_profile_completed;not null;default:false"`
	CV                 string    `gorm:"column:cv"`
	PortfolioURL       string    `gorm:"column:portfolio_url"`
	FCMToken           string    `gorm:"column:fcm_token"`
	CreatedAt          time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (u *User) TableName() string {
	return "users"
}
