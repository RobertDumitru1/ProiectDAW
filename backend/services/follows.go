package services

import "studyhub/models"

func (svc *Services) FollowUser(viewer *models.User, targetID int64) (string, error) {
	target, err := svc.Repo.GetUserByID(targetID)
	if err != nil {
		return "", err
	}
	if !target.ProfileComplete && target.Role != "admin" {
		return "", models.ErrNotFound
	}
	if target.ID == viewer.ID {
		return "", models.Invalid("nu te poti urmari pe tine")
	}

	status := "pending"
	if target.Visibility == "public" {
		status = "accepted"
	}

	if err := svc.Repo.CreateFollow(viewer.ID, target.ID, status); err != nil {
		return "", err
	}
	return status, nil
}

func (svc *Services) UnfollowUser(viewer *models.User, targetID int64) error {
	deleted, err := svc.Repo.DeleteFollow(viewer.ID, targetID)
	if err != nil {
		return err
	}
	if !deleted {
		return models.ErrNotFound
	}
	return nil
}

func (svc *Services) ListFollowRequests(viewer *models.User) ([]models.UserBrief, error) {
	return svc.Repo.ListPendingFollowRequests(viewer.ID)
}

func (svc *Services) AcceptFollowRequest(viewer *models.User, followerID int64) error {
	updated, err := svc.Repo.AcceptFollowRequest(followerID, viewer.ID)
	if err != nil {
		return err
	}
	if !updated {
		return models.ErrNotFound
	}
	return nil
}

func (svc *Services) RejectFollowRequest(viewer *models.User, followerID int64) error {
	deleted, err := svc.Repo.DeletePendingFollowRequest(followerID, viewer.ID)
	if err != nil {
		return err
	}
	if !deleted {
		return models.ErrNotFound
	}
	return nil
}
