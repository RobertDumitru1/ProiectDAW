package services

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"studyhub/models"
	"studyhub/textutil"
)

func (svc *Services) BuildMe(user *models.User) (models.Me, error) {
	pending, err := svc.Repo.CountPendingFollowRequests(user.ID)
	if err != nil {
		return models.Me{}, err
	}

	return models.Me{
		ID:              user.ID,
		FullName:        user.FullName,
		Bio:             user.Bio,
		AvatarURL:       user.AvatarURL,
		Email:           user.Email,
		Role:            user.Role,
		Faculty:         user.Faculty,
		StudyYear:       user.StudyYear,
		Visibility:      user.Visibility,
		ProfileComplete: user.ProfileComplete,
		PendingRequests: pending,
	}, nil
}

func (svc *Services) CanViewProfile(viewer *models.User, target *models.User) (bool, error) {
	if target.Visibility == "public" {
		return true, nil
	}
	if viewer == nil {
		return false, nil
	}
	if viewer.ID == target.ID || viewer.Role == "admin" {
		return true, nil
	}

	status, err := svc.Repo.GetFollowStatus(viewer.ID, target.ID)
	if err != nil {
		return false, err
	}
	return status == "accepted", nil
}

func (svc *Services) BuildUserProfile(viewer *models.User, target *models.User) (models.UserProfile, error) {
	relation := "none"
	if viewer != nil {
		if viewer.ID == target.ID {
			relation = "self"
		} else {
			status, err := svc.Repo.GetFollowStatus(viewer.ID, target.ID)
			if err != nil {
				return models.UserProfile{}, err
			}
			if status != "" {
				relation = status
			}
		}
	}

	full, err := svc.CanViewProfile(viewer, target)
	if err != nil {
		return models.UserProfile{}, err
	}

	profile := models.UserProfile{
		ID:         target.ID,
		FullName:   target.FullName,
		Bio:        target.Bio,
		AvatarURL:  target.AvatarURL,
		Visibility: target.Visibility,
		Relation:   relation,
		Full:       full,
	}
	if !full {
		return profile, nil
	}

	profile.Faculty = target.Faculty
	if target.StudyYear != nil {
		profile.StudyYear = *target.StudyYear
	}

	followersCount, err := svc.Repo.CountFollowers(target.ID)
	if err != nil {
		return models.UserProfile{}, err
	}
	profile.FollowersCount = followersCount

	followingCount, err := svc.Repo.CountFollowing(target.ID)
	if err != nil {
		return models.UserProfile{}, err
	}
	profile.FollowingCount = followingCount

	postsCount, err := svc.Repo.CountUserPosts(target.ID)
	if err != nil {
		return models.UserProfile{}, err
	}
	profile.PostsCount = postsCount

	groups, err := svc.Repo.GetUserGroups(target.ID)
	if err != nil {
		return models.UserProfile{}, err
	}
	profile.Groups = groups

	return profile, nil
}

func (svc *Services) GetVisibleUser(viewer *models.User, targetID int64) (models.UserProfile, error) {
	target, err := svc.Repo.GetUserByID(targetID)
	if err != nil {
		return models.UserProfile{}, err
	}
	if !target.ProfileComplete && target.Role != "admin" {
		return models.UserProfile{}, models.ErrNotFound
	}
	return svc.BuildUserProfile(viewer, target)
}

func (svc *Services) UpdateProfile(userID int64, input models.ProfileInput) (models.Me, error) {
	var cleanEmailPtr *string
	if input.Email != nil {
		cleanEmail := strings.ToLower(strings.TrimSpace(*input.Email))
		if !isValidEmail(cleanEmail) {
			return models.Me{}, models.Invalid("email invalid")
		}
		cleanEmailPtr = &cleanEmail
	}

	fullName, errMsg := validateTextField(input.FullName, "numele", 3, 100)
	if errMsg != "" {
		return models.Me{}, models.Invalid(errMsg)
	}

	bio, errMsg := validateTextField(input.Bio, "descrierea", 1, 300)
	if errMsg != "" {
		return models.Me{}, models.Invalid(errMsg)
	}

	faculty, errMsg := validateTextField(input.Faculty, "facultatea", 2, 100)
	if errMsg != "" {
		return models.Me{}, models.Invalid(errMsg)
	}

	if input.StudyYear < 1 || input.StudyYear > 6 {
		return models.Me{}, models.Invalid("anul de studiu trebuie să fie între 1 și 6")
	}

	if input.Visibility != "public" && input.Visibility != "private" {
		return models.Me{}, models.Invalid("vizibilitate invalidă")
	}

	cleanInput := models.ProfileInput{
		Email:      cleanEmailPtr,
		FullName:   fullName,
		Bio:        bio,
		Faculty:    faculty,
		StudyYear:  input.StudyYear,
		Visibility: input.Visibility,
	}

	updated, err := svc.Repo.UpdateProfile(
		userID,
		cleanInput,
		textutil.Normalize(fullName),
		textutil.Normalize(faculty),
	)
	if err != nil {
		return models.Me{}, err
	}

	return svc.BuildMe(updated)
}

func (svc *Services) SearchUsers(viewer *models.User, input models.UserSearchInput) ([]models.UserProfile, int, error) {
	q := textutil.Normalize(input.Query)
	faculty := textutil.Normalize(input.Faculty)

	studyYear := 0
	rawYear := strings.TrimSpace(input.StudyYear)
	if rawYear != "" {
		parsed, err := strconv.Atoi(rawYear)
		if err != nil || parsed < 1 || parsed > 6 {
			return nil, 0, models.Invalid("anul de studiu trebuie să fie între 1 și 6")
		}
		studyYear = parsed
	}

	if q == "" && faculty == "" && studyYear == 0 {
		return nil, 0, models.Invalid("scrie un nume sau alege un filtru")
	}

	matched, total, err := svc.Repo.SearchCompleteUsers(
		viewer,
		q,
		faculty,
		studyYear,
		input.Page,
		input.Limit,
		input.Sort,
	)
	if err != nil {
		return nil, 0, err
	}

	profiles := make([]models.UserProfile, 0, len(matched))
	for i := range matched {
		profile, err := svc.BuildUserProfile(viewer, &matched[i])
		if err != nil {
			return nil, 0, err
		}
		profiles = append(profiles, profile)
	}

	return profiles, total, nil
}

func validateTextField(raw, label string, min, max int) (string, string) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length < min {
		return "", fmt.Sprintf("%s: minimum %d caractere", label, min)
	}
	if length > max {
		return "", fmt.Sprintf("%s: maximum %d de caractere", label, max)
	}
	return trimmed, ""
}
