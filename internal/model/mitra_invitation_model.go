package model

import "time"

type CreateMitraInvitationRequest struct {
	Note          string `json:"note" validate:"omitempty,max=255"`
	ExpiresInDays int    `json:"expires_in_days" validate:"omitempty,min=1,max=365"`
}

type ListMitraInvitationRequest struct {
	Page   int    `query:"page" json:"page" validate:"omitempty,min=1"`
	Size   int    `query:"size" json:"size" validate:"omitempty,min=1,max=100"`
	Status string `query:"status" json:"status" validate:"omitempty,oneof=active used revoked expired"`
	Search string `query:"search" json:"search" validate:"omitempty,max=100"`
}

type MitraInvitationResponse struct {
	ID        string     `json:"id"`
	Code      string     `json:"code"`
	Note      string     `json:"note,omitempty"`
	Status    string     `json:"status"`
	CreatedBy *string    `json:"created_by,omitempty"`
	UsedBy    *string    `json:"used_by,omitempty"`
	ExpiredAt time.Time  `json:"expired_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type VerifyMitraInvitationRequest struct {
	Code string `json:"code" validate:"required,len=6,numeric"`
}

type VerifyMitraInvitationResponse struct {
	Valid     bool      `json:"valid"`
	Code      string    `json:"code"`
	Note      string    `json:"note,omitempty"`
	ExpiredAt time.Time `json:"expired_at"`
}

type ClaimMitraInvitationRequest struct {
	Code            string `json:"code" validate:"required,len=6,numeric"`
	Email           string `json:"email" validate:"required,email,max=100"`
	Password        string `json:"password" validate:"required,min=6,max=100"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

type ClaimMitraInvitationResponse struct {
	Token    string       `json:"token"`
	User     UserResponse `json:"user"`
	NextStep string       `json:"next_step"`
}
