package repository

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"studyhub/models"
)

func (r *Repository) GetUserByID(id int64) (*models.User, error) {
	var user models.User
	err := r.DB.Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) CreateUser(email, passwordHash string) (*models.User, error) {
	var count int64
	if err := r.DB.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, models.ErrDuplicate
	}

	user := models.User{
		Email:           email,
		PasswordHash:    passwordHash,
		Role:            "student",
		Visibility:      "public",
		ProfileComplete: false,
		CreatedAt:       time.Now().Unix(),
	}

	if err := r.DB.Create(&user).Error; err != nil {
		if strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
			return nil, models.ErrDuplicate
		}
		return nil, err
	}

	return r.GetUserByID(user.ID)
}

func (r *Repository) EnsureAdmin(email, passwordHash string) error {
	existing, err := r.GetUserByEmail(email)
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return err
	}

	if existing != nil {
		return r.DB.Model(&models.User{}).
			Where("id = ?", existing.ID).
			Updates(map[string]any{
				"password_hash": passwordHash,
				"role":          "admin",
			}).Error
	}

	admin := models.User{
		Email:           email,
		PasswordHash:    passwordHash,
		Role:            "admin",
		FullName:        "Administrator",
		NameSearch:      "administrator",
		Visibility:      "private",
		ProfileComplete: false,
		CreatedAt:       time.Now().Unix(),
	}
	return r.DB.Create(&admin).Error
}

func (r *Repository) UpdateProfile(userID int64, input models.ProfileInput, nameSearch, facultySearch string) (*models.User, error) {
	err := r.DB.Transaction(func(tx *gorm.DB) error {
		var current models.User
		if err := tx.Where("id = ?", userID).First(&current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return models.ErrNotFound
			}
			return err
		}

		emailToSave := current.Email
		if input.Email != nil && *input.Email != current.Email {
			var existingCount int64
			err := tx.Model(&models.User{}).
				Where("email = ? AND id != ?", *input.Email, userID).
				Count(&existingCount).Error
			if err != nil {
				return err
			}
			if existingCount > 0 {
				return models.ErrDuplicate
			}
			emailToSave = *input.Email
		}

		complete := input.FullName != "" &&
			input.Bio != "" &&
			current.AvatarURL != "" &&
			input.Faculty != "" &&
			input.StudyYear >= 1 &&
			input.StudyYear <= 6

		err := tx.Model(&models.User{}).
			Where("id = ?", userID).
			Updates(map[string]any{
				"email":            emailToSave,
				"full_name":        input.FullName,
				"name_search":      nameSearch,
				"bio":              input.Bio,
				"faculty":          input.Faculty,
				"faculty_search":   facultySearch,
				"study_year":       input.StudyYear,
				"visibility":       input.Visibility,
				"profile_complete": complete,
			}).Error
		if err != nil {
			if strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
				return models.ErrDuplicate
			}
			return err
		}

		if current.Visibility == "private" && input.Visibility == "public" {
			err := tx.Table("follows").
				Where("followed_id = ? AND status = 'pending'", userID).
				Update("status", "accepted").Error
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return r.GetUserByID(userID)
}

func (r *Repository) UpdateAvatar(userID int64, avatarURL string) (*models.User, error) {
	current, err := r.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	complete := current.FullName != "" &&
		current.Bio != "" &&
		avatarURL != "" &&
		current.Faculty != "" &&
		current.StudyYear != nil

	err = r.DB.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"avatar_url":       avatarURL,
			"profile_complete": complete,
		}).Error
	if err != nil {
		return nil, err
	}

	return r.GetUserByID(userID)
}

func (r *Repository) CountPendingFollowRequests(userID int64) (int, error) {
	var count int64
	err := r.DB.Table("follows").
		Where("followed_id = ? AND status = 'pending'", userID).
		Count(&count).Error
	return int(count), err
}

func (r *Repository) GetFollowStatus(followerID, followedID int64) (string, error) {
	var row struct {
		Status string
	}
	err := r.DB.Table("follows").
		Select("status").
		Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Status, nil
}

func (r *Repository) CountFollowers(userID int64) (int, error) {
	var count int64
	err := r.DB.Table("follows").
		Where("followed_id = ? AND status = 'accepted'", userID).
		Count(&count).Error
	return int(count), err
}

func (r *Repository) CountFollowing(userID int64) (int, error) {
	var count int64
	err := r.DB.Table("follows").
		Where("follower_id = ? AND status = 'accepted'", userID).
		Count(&count).Error
	return int(count), err
}

func (r *Repository) CountUserPosts(userID int64) (int, error) {
	var count int64
	err := r.DB.Table("posts").
		Where("author_id = ?", userID).
		Count(&count).Error
	return int(count), err
}

func (r *Repository) GetUserGroups(userID int64) ([]models.GroupBrief, error) {
	groups := []models.GroupBrief{}
	err := r.DB.Table("group_members AS gm").
		Select("g.id, g.name, g.subject").
		Joins("JOIN study_groups g ON g.id = gm.group_id").
		Where("gm.user_id = ? AND gm.status = 'accepted'", userID).
		Order("g.created_at DESC, g.id DESC").
		Scan(&groups).Error
	if err != nil {
		return nil, err
	}
	if groups == nil {
		groups = []models.GroupBrief{}
	}
	return groups, nil
}

func (r *Repository) SearchCompleteUsers(
	viewer *models.User,
	normalizedQuery string,
	normalizedFaculty string,
	studyYear int,
	page int,
	limit int,
	sortBy string,
) ([]models.User, int, error) {
	base := r.DB.Model(&models.User{}).Where("profile_complete = 1")

	if normalizedQuery != "" {
		pattern := "%" + escapeLike(normalizedQuery) + "%"
		base = base.Where("name_search LIKE ? ESCAPE '\\'", pattern)
	}

	if normalizedFaculty != "" || studyYear > 0 {
		if viewer == nil {
			base = base.Where("visibility = 'public'")
		} else if viewer.Role != "admin" {
			base = base.Where(
				"(visibility = 'public' OR id = ? OR EXISTS (SELECT 1 FROM follows WHERE follower_id = ? AND followed_id = users.id AND status = 'accepted'))",
				viewer.ID, viewer.ID,
			)
		}

		if normalizedFaculty != "" {
			facPattern := "%" + escapeLike(normalizedFaculty) + "%"
			base = base.Where("faculty_search LIKE ? ESCAPE '\\'", facPattern)
		}
		if studyYear > 0 {
			base = base.Where("study_year = ?", studyYear)
		}
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderClause := "name_search ASC, id ASC"
	if sortBy == "newest" {
		orderClause = "created_at DESC, id DESC"
	}

	var users []models.User
	offset := (page - 1) * limit
	err := base.Order(orderClause).
		Limit(limit).
		Offset(offset).
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, int(total), nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
