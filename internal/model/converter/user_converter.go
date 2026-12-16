package converter

import (
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
)

func UserToResponse(user *entity.User) *model.UserResponse {
	return &model.UserResponse{
		ID:                 user.ID,
		NIM:                user.NIM,
		Name:               user.Name,
		Email:              user.Email,
		Role:               user.Role,
		ProfilePicture:     user.ProfilePicture,
		Location:           user.Location,
		Address:            user.Address,
		Industry:           user.Industry,
		Description:        user.Description,
		Phone:              user.Phone,
		Website:            user.Website,
		IsProfileCompleted: user.IsProfileCompleted,
		CV:                 user.CV,
		PortfolioURL:       user.PortfolioURL,
		FCMToken:           user.FCMToken,
		CreatedAt:          user.CreatedAt,
		UpdatedAt:          user.UpdatedAt,
	}
}

func UserToLoginResponse(user *entity.User, token string) *model.LoginResponse {
	return &model.LoginResponse{
		Token: token,
		User:  *UserToResponse(user),
	}
}

func UsersToResponses(users []entity.User) []*model.UserResponse {
	responses := make([]*model.UserResponse, len(users))
	for i := range users {
		responses[i] = UserToResponse(&users[i])
	}
	return responses
}
