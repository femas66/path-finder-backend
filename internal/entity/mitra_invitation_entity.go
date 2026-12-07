package entity

import "time"

const (
	InvitationStatusActive  = "active"
	InvitationStatusUsed    = "used"
	InvitationStatusRevoked = "revoked"
	InvitationStatusExpired = "expired"
)

type MitraInvitation struct {
	ID        string     `gorm:"column:id;primaryKey"`
	Code      string     `gorm:"column:code;type:varchar(6);uniqueIndex;not null"`
	Note      string     `gorm:"column:note;type:varchar(255)"`
	Status    string     `gorm:"column:status;type:varchar(20);not null;default:'active';index"`
	CreatedBy *string    `gorm:"column:created_by;index"`
	Creator   *User      `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	UsedBy    *string    `gorm:"column:used_by;index"`
	UsedUser  *User      `gorm:"foreignKey:UsedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	ExpiredAt time.Time  `gorm:"column:expired_at;not null;index"`
	UsedAt    *time.Time `gorm:"column:used_at"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (m *MitraInvitation) TableName() string {
	return "mitra_invitations"
}

// EffectiveStatus resolves active invitations past ExpiredAt as expired without mutating persisted state.
func (m *MitraInvitation) EffectiveStatus(now time.Time) string {
	if m.Status == InvitationStatusActive && now.After(m.ExpiredAt) {
		return InvitationStatusExpired
	}
	return m.Status
}
