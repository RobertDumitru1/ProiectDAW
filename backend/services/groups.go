package services

import (
	"studyhub/models"
	"studyhub/textutil"
)

func (svc *Services) ListGroups(viewer *models.User, query string, params models.ListParams) ([]models.Group, int, error) {
	return svc.Repo.ListGroups(viewer.ID, textutil.Normalize(query), params.Page, params.Limit)
}

func (svc *Services) GetGroup(viewer *models.User, groupID int64) (models.Group, error) {
	group, err := svc.Repo.GetGroupViewByID(groupID, viewer.ID)
	if err != nil {
		return models.Group{}, err
	}

	members, err := svc.Repo.ListGroupUsers(groupID, "accepted")
	if err != nil {
		return models.Group{}, err
	}
	group.Members = members
	return group, nil
}

func (svc *Services) CreateGroup(moderator *models.User, input models.GroupInput) (models.Group, error) {
	name, errMsg := validateTextField(input.Name, "denumirea", 3, 100)
	if errMsg != "" {
		return models.Group{}, models.Invalid(errMsg)
	}

	subject, errMsg := validateTextField(input.Subject, "materia", 2, 100)
	if errMsg != "" {
		return models.Group{}, models.Invalid(errMsg)
	}

	description, errMsg := validateTextField(input.Description, "descrierea", 10, 500)
	if errMsg != "" {
		return models.Group{}, models.Invalid(errMsg)
	}

	groupID, err := svc.Repo.CreateGroup(models.GroupRow{
		ModeratorID:   moderator.ID,
		Name:          name,
		NameSearch:    textutil.Normalize(name),
		Subject:       subject,
		SubjectSearch: textutil.Normalize(subject),
		Description:   description,
	})
	if err != nil {
		return models.Group{}, err
	}
	return svc.Repo.GetGroupViewByID(groupID, moderator.ID)
}

func (svc *Services) DeleteGroup(actor *models.User, groupID int64) error {
	group, err := svc.Repo.GetGroupRowByID(groupID)
	if err != nil {
		return err
	}
	if group.ModeratorID != actor.ID && actor.Role != "admin" {
		return models.ErrForbidden
	}
	return svc.Repo.DeleteGroup(groupID)
}

func (svc *Services) JoinGroup(user *models.User, groupID int64) error {
	if _, err := svc.Repo.GetGroupRowByID(groupID); err != nil {
		return err
	}
	return svc.Repo.CreateGroupRequest(groupID, user.ID)
}

func (svc *Services) LeaveGroup(user *models.User, groupID int64) error {
	group, err := svc.Repo.GetGroupRowByID(groupID)
	if err != nil {
		return err
	}
	if group.ModeratorID == user.ID {
		return models.ErrModeratorLeave
	}

	deleted, err := svc.Repo.DeleteGroupMember(groupID, user.ID)
	if err != nil {
		return err
	}
	if !deleted {
		return models.ErrNotMember
	}
	return nil
}

func (svc *Services) ListGroupRequests(actor *models.User, groupID int64) ([]models.UserBrief, error) {
	if _, err := svc.moderatedGroup(actor, groupID); err != nil {
		return nil, err
	}
	return svc.Repo.ListGroupUsers(groupID, "pending")
}

func (svc *Services) AcceptGroupRequest(actor *models.User, groupID, userID int64) error {
	if _, err := svc.moderatedGroup(actor, groupID); err != nil {
		return err
	}

	updated, err := svc.Repo.AcceptGroupRequest(groupID, userID)
	if err != nil {
		return err
	}
	if !updated {
		return models.ErrNotListed
	}
	return nil
}

func (svc *Services) RejectGroupRequest(actor *models.User, groupID, userID int64) error {
	if _, err := svc.moderatedGroup(actor, groupID); err != nil {
		return err
	}
	return svc.removeFromGroup(groupID, userID, "pending")
}

func (svc *Services) RemoveGroupMember(actor *models.User, groupID, userID int64) error {
	group, err := svc.moderatedGroup(actor, groupID)
	if err != nil {
		return err
	}
	if group.ModeratorID == userID {
		return models.ErrModeratorRemove
	}
	return svc.removeFromGroup(groupID, userID, "accepted")
}

func (svc *Services) moderatedGroup(actor *models.User, groupID int64) (*models.GroupRow, error) {
	group, err := svc.Repo.GetGroupRowByID(groupID)
	if err != nil {
		return nil, err
	}
	if group.ModeratorID != actor.ID {
		return nil, models.ErrForbidden
	}
	return group, nil
}

func (svc *Services) removeFromGroup(groupID, userID int64, status string) error {
	deleted, err := svc.Repo.DeleteGroupMemberWithStatus(groupID, userID, status)
	if err != nil {
		return err
	}
	if !deleted {
		return models.ErrNotListed
	}
	return nil
}
