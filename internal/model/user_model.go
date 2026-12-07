package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type RegisterUserRequest struct {
	Name            string `json:"name" validate:"required,min=3,max=100"`
	Email           string `json:"email" validate:"required,email,max=100"`
	Password        string `json:"password" validate:"required,min=6,max=100"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
	Role            string `json:"role" validate:"omitempty,oneof=mahasiswa"`
}

type LoginUserRequest struct {
	Email    string `json:"email" validate:"required,email,max=100"`
	Password string `json:"password" validate:"required,min=6,max=100"`
}

type UserResponse struct {
	ID                 string    `json:"id"`
	NIM                string    `json:"nim,omitempty"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	Role               string    `json:"role"`
	ProfilePicture     string    `json:"profile_picture,omitempty"`
	Location           string    `json:"location,omitempty"`
	Address            string    `json:"address,omitempty"`
	Industry           string    `json:"industry,omitempty"`
	Description        string    `json:"description,omitempty"`
	Phone              string    `json:"phone,omitempty"`
	Website            string    `json:"website,omitempty"`
	IsProfileCompleted bool      `json:"is_profile_completed"`
	CV                 string    `json:"cv,omitempty"`
	PortfolioURL       string    `json:"portfolio_url,omitempty"`
	FCMToken           string    `json:"fcm_token,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type mitraProfileAliases struct {
	Name           string
	NamaMitra      string
	NamaPerusahaan string
	Address        string
	Alamat         string
	Industry       string
	BidangIndustri string
	Description    string
	Deskripsi      string
	Phone          string
	NoTelepon      string
	Website        string
	Location       string
	Lokasi         string
	ProfilePicture string
	FotoProfile    string
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func (a mitraProfileAliases) getName() string {
	return firstNonEmpty(a.NamaMitra, a.NamaPerusahaan, a.Name)
}

func (a mitraProfileAliases) getAddress() string {
	return firstNonEmpty(a.Alamat, a.Address)
}

func (a mitraProfileAliases) getIndustry() string {
	return firstNonEmpty(a.BidangIndustri, a.Industry)
}

func (a mitraProfileAliases) getDescription() string {
	return firstNonEmpty(a.Deskripsi, a.Description)
}

func (a mitraProfileAliases) getPhone() string {
	return firstNonEmpty(a.NoTelepon, a.Phone)
}

func (a mitraProfileAliases) getWebsite() string {
	return a.Website
}

func (a mitraProfileAliases) getLocation() string {
	return firstNonEmpty(a.Lokasi, a.Location)
}

func (a mitraProfileAliases) getProfilePicture() string {
	return firstNonEmpty(a.FotoProfile, a.ProfilePicture)
}

func (a mitraProfileAliases) validateAliasConflicts() error {
	pairs := []struct {
		primaryName string
		primaryVal  string
		aliasName   string
		aliasVal    string
	}{
		{"name", a.Name, "nama_mitra", a.NamaMitra},
		{"name", a.Name, "nama_perusahaan", a.NamaPerusahaan},
		{"nama_mitra", a.NamaMitra, "nama_perusahaan", a.NamaPerusahaan},
		{"address", a.Address, "alamat", a.Alamat},
		{"industry", a.Industry, "bidang_industri", a.BidangIndustri},
		{"description", a.Description, "deskripsi", a.Deskripsi},
		{"phone", a.Phone, "no_telepon", a.NoTelepon},
		{"location", a.Location, "lokasi", a.Lokasi},
		{"profile_picture", a.ProfilePicture, "foto_profile", a.FotoProfile},
	}

	for _, p := range pairs {
		if p.primaryVal != "" && p.aliasVal != "" && p.primaryVal != p.aliasVal {
			return fmt.Errorf("parameter '%s' dan '%s' dikirim bersamaan dengan nilai berbeda", p.primaryName, p.aliasName)
		}
	}
	return nil
}

type UpdateMitraProfileRequest struct {
	Name           string `json:"name" validate:"omitempty,min=2,max=150"`
	NamaMitra      string `json:"nama_mitra" validate:"omitempty,min=2,max=150"`
	NamaPerusahaan string `json:"nama_perusahaan" validate:"omitempty,min=2,max=150"`
	Address        string `json:"address" validate:"omitempty,min=5,max=500"`
	Alamat         string `json:"alamat" validate:"omitempty,min=5,max=500"`
	Industry       string `json:"industry" validate:"omitempty,min=2,max=150"`
	BidangIndustri string `json:"bidang_industri" validate:"omitempty,min=2,max=150"`
	Description    string `json:"description" validate:"omitempty,max=2000"`
	Deskripsi      string `json:"deskripsi" validate:"omitempty,max=2000"`
	Phone          string `json:"phone" validate:"omitempty,min=6,max=30"`
	NoTelepon      string `json:"no_telepon" validate:"omitempty,min=6,max=30"`
	Website        string `json:"website" validate:"omitempty,http_url,max=255"`
	Location       string `json:"location" validate:"omitempty,max=255"`
	Lokasi         string `json:"lokasi" validate:"omitempty,max=255"`
	ProfilePicture string `json:"profile_picture" validate:"omitempty,http_url,max=500"`
	FotoProfile    string `json:"foto_profile" validate:"omitempty,http_url,max=500"`
}

func (r *UpdateMitraProfileRequest) aliases() mitraProfileAliases {
	return mitraProfileAliases(*r)
}

func (r *UpdateMitraProfileRequest) GetName() string {
	return r.aliases().getName()
}

func (r *UpdateMitraProfileRequest) GetAddress() string {
	return r.aliases().getAddress()
}

func (r *UpdateMitraProfileRequest) GetIndustry() string {
	return r.aliases().getIndustry()
}

func (r *UpdateMitraProfileRequest) GetDescription() string {
	return r.aliases().getDescription()
}

func (r *UpdateMitraProfileRequest) GetPhone() string {
	return r.aliases().getPhone()
}

func (r *UpdateMitraProfileRequest) GetWebsite() string {
	return r.aliases().getWebsite()
}

func (r *UpdateMitraProfileRequest) GetLocation() string {
	return r.aliases().getLocation()
}

func (r *UpdateMitraProfileRequest) GetProfilePicture() string {
	return r.aliases().getProfilePicture()
}

func (r *UpdateMitraProfileRequest) ValidateAliasConflicts() error {
	return r.aliases().validateAliasConflicts()
}

type UpdateCompanyProfileRequest = UpdateMitraProfileRequest

type OnboardingMitraProfileRequest struct {
	Name           string `json:"name" validate:"omitempty,min=2,max=150"`
	NamaMitra      string `json:"nama_mitra" validate:"omitempty,min=2,max=150"`
	NamaPerusahaan string `json:"nama_perusahaan" validate:"omitempty,min=2,max=150"`
	Address        string `json:"address" validate:"omitempty,min=5,max=500"`
	Alamat         string `json:"alamat" validate:"omitempty,min=5,max=500"`
	Industry       string `json:"industry" validate:"omitempty,min=2,max=150"`
	BidangIndustri string `json:"bidang_industri" validate:"omitempty,min=2,max=150"`
	Description    string `json:"description" validate:"omitempty,max=2000"`
	Deskripsi      string `json:"deskripsi" validate:"omitempty,max=2000"`
	Phone          string `json:"phone" validate:"omitempty,min=6,max=30"`
	NoTelepon      string `json:"no_telepon" validate:"omitempty,min=6,max=30"`
	Website        string `json:"website" validate:"omitempty,http_url,max=255"`
	Location       string `json:"location" validate:"omitempty,max=255"`
	Lokasi         string `json:"lokasi" validate:"omitempty,max=255"`
	ProfilePicture string `json:"profile_picture" validate:"omitempty,http_url,max=500"`
	FotoProfile    string `json:"foto_profile" validate:"omitempty,http_url,max=500"`
}

func (r *OnboardingMitraProfileRequest) aliases() mitraProfileAliases {
	return mitraProfileAliases(*r)
}

func (r *OnboardingMitraProfileRequest) GetName() string {
	return r.aliases().getName()
}

func (r *OnboardingMitraProfileRequest) GetAddress() string {
	return r.aliases().getAddress()
}

func (r *OnboardingMitraProfileRequest) GetIndustry() string {
	return r.aliases().getIndustry()
}

func (r *OnboardingMitraProfileRequest) GetDescription() string {
	return r.aliases().getDescription()
}

func (r *OnboardingMitraProfileRequest) GetPhone() string {
	return r.aliases().getPhone()
}

func (r *OnboardingMitraProfileRequest) GetWebsite() string {
	return r.aliases().getWebsite()
}

func (r *OnboardingMitraProfileRequest) GetLocation() string {
	return r.aliases().getLocation()
}

func (r *OnboardingMitraProfileRequest) GetProfilePicture() string {
	return r.aliases().getProfilePicture()
}

func (r *OnboardingMitraProfileRequest) ValidateAliasConflicts() error {
	return r.aliases().validateAliasConflicts()
}

func (r *OnboardingMitraProfileRequest) ValidateRequired() error {
	if strings.TrimSpace(r.GetName()) == "" {
		return errors.New("parameter 'name' atau 'nama_perusahaan' wajib diisi")
	}
	if strings.TrimSpace(r.GetAddress()) == "" {
		return errors.New("parameter 'address' atau 'alamat' wajib diisi")
	}
	if strings.TrimSpace(r.GetIndustry()) == "" {
		return errors.New("parameter 'industry' atau 'bidang_industri' wajib diisi")
	}
	return nil
}

type UpdateMahasiswaProfileRequest struct {
	Location       string `json:"location" validate:"omitempty,max=255"`
	Lokasi         string `json:"lokasi" validate:"omitempty,max=255"`
	ProfilePicture string `json:"profile_picture" validate:"omitempty,http_url,max=500"`
	FotoProfile    string `json:"foto_profile" validate:"omitempty,http_url,max=500"`
	CV             string `json:"cv" validate:"omitempty,http_url,max=500"`
	PortfolioURL   string `json:"portfolio_url" validate:"omitempty,http_url,max=500"`
	LinkPortofolio string `json:"link_portofolio" validate:"omitempty,http_url,max=500"`
}

func (r *UpdateMahasiswaProfileRequest) GetLocation() string {
	if r.Lokasi != "" {
		return r.Lokasi
	}
	return r.Location
}

func (r *UpdateMahasiswaProfileRequest) GetProfilePicture() string {
	if r.FotoProfile != "" {
		return r.FotoProfile
	}
	return r.ProfilePicture
}

func (r *UpdateMahasiswaProfileRequest) GetCV() string {
	return r.CV
}

func (r *UpdateMahasiswaProfileRequest) GetPortfolioURL() string {
	if r.LinkPortofolio != "" {
		return r.LinkPortofolio
	}
	return r.PortfolioURL
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email,max=100"`
}

type ForgotPasswordResponse struct {
	Email string `json:"email"`
}

type VerifyResetCodeRequest struct {
	Email string `json:"email" validate:"required,email,max=100"`
	Code  string `json:"code" validate:"required,len=6"`
}

type VerifyResetCodeResponse struct {
	Email string `json:"email"`
	Valid bool   `json:"valid"`
}

type ResetPasswordRequest struct {
	Email           string `json:"email" validate:"required,email,max=100"`
	Code            string `json:"code" validate:"required,len=6"`
	Password        string `json:"password" validate:"required,min=6,max=100"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=Password"`
}

type VerifyUserRequest struct {
	Token string `validate:"required,max=100"`
}

type UpdateFCMTokenRequest struct {
	FCMToken string `json:"fcm_token" validate:"required,min=10,max=500"`
}
