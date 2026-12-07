package model

type AdminStatisticsSummary struct {
	TotalMahasiswa              int64   `json:"total_mahasiswa"`
	TotalMitra                  int64   `json:"total_mitra"`
	TotalAdmin                  int64   `json:"total_admin"`
	TotalJobs                   int64   `json:"total_jobs"`
	ActiveJobs                  int64   `json:"active_jobs"`
	ClosedJobs                  int64   `json:"closed_jobs"`
	TotalApplications           int64   `json:"total_applications"`
	PendingApplications         int64   `json:"pending_applications"`
	AcceptedApplications        int64   `json:"accepted_applications"`
	RejectedApplications        int64   `json:"rejected_applications"`
	MahasiswaWithStory          int64   `json:"mahasiswa_with_story"`
	MahasiswaWithoutStory       int64   `json:"mahasiswa_without_story"`
	MahasiswaAcceptedInternship int64   `json:"mahasiswa_accepted_internship"`
	InternshipAbsorptionRate    float64 `json:"internship_absorption_rate"`
	TotalInvitations            int64   `json:"total_invitations"`
	ActiveInvitations           int64   `json:"active_invitations"`
	UsedInvitations             int64   `json:"used_invitations"`
	RevokedInvitations          int64   `json:"revoked_invitations"`
	ExpiredInvitations          int64   `json:"expired_invitations"`
}

type JobCategoryStat struct {
	Category string `json:"category"`
	Total    int64  `json:"total"`
	Active   int64  `json:"active"`
	Closed   int64  `json:"closed"`
}

type ApplicationStatusStat struct {
	Pending        int64   `json:"pending"`
	Accepted       int64   `json:"accepted"`
	Rejected       int64   `json:"rejected"`
	AcceptanceRate float64 `json:"acceptance_rate"`
}

type TopCompanyStat struct {
	MitraID              string `json:"mitra_id"`
	CompanyName          string `json:"company_name"`
	TotalJobs            int64  `json:"total_jobs"`
	TotalApplications    int64  `json:"total_applications"`
	AcceptedApplications int64  `json:"accepted_applications"`
}

type MonthlyTrendStat struct {
	Month                string `json:"month"`
	NewMahasiswa         int64  `json:"new_mahasiswa"`
	NewMitra             int64  `json:"new_mitra"`
	NewJobs              int64  `json:"new_jobs"`
	NewApplications      int64  `json:"new_applications"`
	AcceptedApplications int64  `json:"accepted_applications"`
}

type AdminStatisticsResponse struct {
	Months              int                    `json:"months"`
	Summary             AdminStatisticsSummary `json:"summary"`
	JobCategories       []JobCategoryStat      `json:"job_categories"`
	ApplicationStatuses ApplicationStatusStat  `json:"application_statuses"`
	TopCompanies        []TopCompanyStat       `json:"top_companies"`
	MonthlyTrends       []MonthlyTrendStat     `json:"monthly_trends"`
}
