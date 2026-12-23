package repository

import (
	"strings"
	"time"

	"studyhub/models"
)

func (r *Repository) CreateFollow(followerID, followedID int64, status string) error {
	existing, err := r.GetFollowStatus(followerID, followedID)
	if err != nil {
		return err
	}
	if existing != "" {
		return models.ErrDuplicate
	}

	follow := models.Follow{
		FollowerID: followerID,
		FollowedID: followedID,
		Status:     status,
		CreatedAt:  time.Now().Unix(),
	}
	if err := r.DB.Create(&follow).Error; err != nil {
		if strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
			return models.ErrDuplicate
		}
		return err
	}
	return nil
}

func (r *Repository) DeleteFollow(followerID, followedID int64) (bool, error) {
	res := r.DB.Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Delete(&models.Follow{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *Repository) ListPendingFollowRequests(userID int64) ([]models.UserBrief, error) {
	items := []models.UserBrief{}
	err := r.DB.Table("follows AS f").
		Select("u.id, u.full_name, u.bio, u.avatar_url").
		Joins("JOIN users u ON u.id = f.follower_id").
		Where("f.followed_id = ? AND f.status = 'pending'", userID).
		Order("f.created_at DESC, u.id DESC").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.UserBrief{}
	}
	return items, nil
}

func (r *Repository) AcceptFollowRequest(followerID, followedID int64) (bool, error) {
	res := r.DB.Model(&models.Follow{}).
		Where("follower_id = ? AND followed_id = ? AND status = 'pending'", followerID, followedID).
		Update("status", "accepted")
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *Repository) DeletePendingFollowRequest(followerID, followedID int64) (bool, error) {
	res := r.DB.Where("follower_id = ? AND followed_id = ? AND status = 'pending'", followerID, followedID).
		Delete(&models.Follow{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
