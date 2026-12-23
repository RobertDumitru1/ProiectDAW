package services

import "studyhub/models"

func (svc *Services) ListAccounts(params models.ListParams) ([]models.AdminUser, int, error) {
	users, total, err := svc.Repo.ListUsers(params.Page, params.Limit)
	if err != nil {
		return nil, 0, err
	}

	accounts := make([]models.AdminUser, 0, len(users))
	for i := range users {
		me, err := svc.BuildMe(&users[i])
		if err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, models.AdminUser{Me: me, CreatedAt: users[i].CreatedAt})
	}
	return accounts, total, nil
}

func (svc *Services) DeleteAccount(userID int64) error {
	user, err := svc.Repo.GetUserByID(userID)
	if err != nil {
		return err
	}
	if user.Role == "admin" {
		return models.ErrForbidden
	}

	if err := svc.Repo.DeleteStudent(userID); err != nil {
		return err
	}
	svc.removeAvatarFile(user.AvatarURL)
	return nil
}
