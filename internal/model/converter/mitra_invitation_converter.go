package converter

import (
	"time"

	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
)

func MitraInvitationToResponse(inv *entity.MitraInvitation, now time.Time) *model.MitraInvitationResponse {
	if inv == nil {
		return nil
	}

	return &model.MitraInvitationResponse{
		ID:        inv.ID,
		Code:      inv.Code,
		Note:      inv.Note,
		Status:    inv.EffectiveStatus(now),
		CreatedBy: inv.CreatedBy,
		UsedBy:    inv.UsedBy,
		ExpiredAt: inv.ExpiredAt,
		UsedAt:    inv.UsedAt,
		CreatedAt: inv.CreatedAt,
		UpdatedAt: inv.UpdatedAt,
	}
}

func MitraInvitationsToResponses(invs []entity.MitraInvitation, now time.Time) []model.MitraInvitationResponse {
	responses := make([]model.MitraInvitationResponse, 0, len(invs))
	for i := range invs {
		if res := MitraInvitationToResponse(&invs[i], now); res != nil {
			responses = append(responses, *res)
		}
	}
	return responses
}
