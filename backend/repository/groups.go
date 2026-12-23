package repository

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"studyhub/models"
)

type scannedGroup struct {
	ID                 int64
	Name               string
	Subject            string
	Description        string
	CreatedAt          int64
	UpdatedAt          int64
	ModeratorID        int64
	ModeratorFullName  string
	ModeratorBio       string
	ModeratorAvatarURL string
	MembersCount       int
	MyStatus           string
}

func (sg scannedGroup) toModel() models.Group {
	return models.Group{
		ID:           sg.ID,
		Name:         sg.Name,
		Subject:      sg.Subject,
		Description:  sg.Description,
		CreatedAt:    sg.CreatedAt,
		UpdatedAt:    sg.UpdatedAt,
		MembersCount: sg.MembersCount,
		MyStatus:     sg.MyStatus,
		Moderator: models.UserBrief{
			ID:        sg.ModeratorID,
			FullName:  sg.ModeratorFullName,
			Bio:       sg.ModeratorBio,
			AvatarURL: sg.ModeratorAvatarURL,
		},
	}
}

func (r *Repository) CreateGroup(row models.GroupRow) (int64, error) {
	now := time.Now().Unix()
	row.CreatedAt = now
	row.UpdatedAt = now

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return tx.Create(&models.GroupMember{
			GroupID:   row.ID,
			UserID:    row.ModeratorID,
			Status:    "accepted",
			CreatedAt: now,
		}).Error
	})
	if err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (r *Repository) GetGroupRowByID(groupID int64) (*models.GroupRow, error) {
	var row models.GroupRow
	err := r.DB.Where("id = ?", groupID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) GetGroupViewByID(groupID, viewerID int64) (models.Group, error) {
	var sg scannedGroup
	err := r.groupSelectBase(viewerID).
		Where("g.id = ?", groupID).
		Take(&sg).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Group{}, models.ErrNotFound
	}
	if err != nil {
		return models.Group{}, err
	}
	return sg.toModel(), nil
}

func (r *Repository) ListGroups(viewerID int64, normalizedQuery string, page, limit int) ([]models.Group, int, error) {
	var total int64
	countQuery := applyGroupSearch(r.DB.Table("study_groups AS g"), normalizedQuery)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []scannedGroup
	err := applyGroupSearch(r.groupSelectBase(viewerID), normalizedQuery).
		Order("g.created_at DESC, g.id DESC").
		Limit(limit).
		Offset((page - 1) * limit).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	groups := make([]models.Group, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, row.toModel())
	}
	return groups, int(total), nil
}

func (r *Repository) DeleteGroup(groupID int64) error {
	res := r.DB.Where("id = ?", groupID).Delete(&models.GroupRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (r *Repository) ListGroupUsers(groupID int64, status string) ([]models.UserBrief, error) {
	items := []models.UserBrief{}
	err := r.DB.Table("group_members AS gm").
		Select("u.id, u.full_name, u.bio, u.avatar_url").
		Joins("JOIN users u ON u.id = gm.user_id").
		Joins("JOIN study_groups g ON g.id = gm.group_id").
		Where("gm.group_id = ? AND gm.status = ?", groupID, status).
		Order("CASE WHEN gm.user_id = g.moderator_id THEN 0 ELSE 1 END, gm.created_at ASC, u.id ASC").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.UserBrief{}
	}
	return items, nil
}

func (r *Repository) CreateGroupRequest(groupID, userID int64) error {
	err := r.DB.Create(&models.GroupMember{
		GroupID:   groupID,
		UserID:    userID,
		Status:    "pending",
		CreatedAt: time.Now().Unix(),
	}).Error
	if err != nil && strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
		return models.ErrDuplicate
	}
	return err
}

func (r *Repository) AcceptGroupRequest(groupID, userID int64) (bool, error) {
	res := r.DB.Model(&models.GroupMember{}).
		Where("group_id = ? AND user_id = ? AND status = 'pending'", groupID, userID).
		Update("status", "accepted")
	return res.RowsAffected > 0, res.Error
}

func (r *Repository) DeleteGroupMember(groupID, userID int64) (bool, error) {
	res := r.DB.Where("group_id = ? AND user_id = ?", groupID, userID).
		Delete(&models.GroupMember{})
	return res.RowsAffected > 0, res.Error
}

func (r *Repository) DeleteGroupMemberWithStatus(groupID, userID int64, status string) (bool, error) {
	res := r.DB.Where("group_id = ? AND user_id = ? AND status = ?", groupID, userID, status).
		Delete(&models.GroupMember{})
	return res.RowsAffected > 0, res.Error
}

func (r *Repository) groupSelectBase(viewerID int64) *gorm.DB {
	selectCols := `
		g.id,
		g.name,
		g.subject,
		g.description,
		g.created_at,
		g.updated_at,
		u.id AS moderator_id,
		u.full_name AS moderator_full_name,
		u.bio AS moderator_bio,
		u.avatar_url AS moderator_avatar_url,
		(SELECT COUNT(*) FROM group_members c WHERE c.group_id = g.id AND c.status = 'accepted') AS members_count,
		CASE WHEN g.moderator_id = ? THEN 'moderator'
			ELSE COALESCE((SELECT m.status FROM group_members m WHERE m.group_id = g.id AND m.user_id = ?), 'none')
		END AS my_status
	`
	return r.DB.Table("study_groups AS g").
		Select(selectCols, viewerID, viewerID).
		Joins("JOIN users u ON u.id = g.moderator_id")
}

func applyGroupSearch(db *gorm.DB, normalizedQuery string) *gorm.DB {
	if normalizedQuery == "" {
		return db
	}
	pattern := "%" + escapeLike(normalizedQuery) + "%"
	return db.Where("(g.name_search || ' ' || g.subject_search) LIKE ? ESCAPE '\\'", pattern)
}
