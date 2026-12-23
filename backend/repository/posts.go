package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"studyhub/models"
)

type PostQueryFilter struct {
	NormalizedQuery   string
	Kind              string
	NormalizedSubject string
	Page              int
	Limit             int
	Sort              string
}

type scannedPost struct {
	ID              int64
	Kind            string
	Title           string
	Subject         string
	Content         string
	CreatedAt       int64
	UpdatedAt       int64
	AuthorID        int64
	AuthorFullName  string
	AuthorBio       string
	AuthorAvatarURL string
	LikesCount      int
	LikedByMeInt    int
}

func (sp scannedPost) toModel() models.Post {
	return models.Post{
		ID:         sp.ID,
		Kind:       sp.Kind,
		Title:      sp.Title,
		Subject:    sp.Subject,
		Content:    sp.Content,
		CreatedAt:  sp.CreatedAt,
		UpdatedAt:  sp.UpdatedAt,
		LikesCount: sp.LikesCount,
		LikedByMe:  sp.LikedByMeInt == 1,
		Author: models.UserBrief{
			ID:        sp.AuthorID,
			FullName:  sp.AuthorFullName,
			Bio:       sp.AuthorBio,
			AvatarURL: sp.AuthorAvatarURL,
		},
	}
}

func (r *Repository) GetPostRowByID(postID int64) (*models.PostRow, error) {
	var row models.PostRow
	err := r.DB.Where("id = ?", postID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) GetPostViewByID(postID int64, viewerID int64) (models.Post, error) {
	var sp scannedPost
	err := r.postSelectBase(viewerID).
		Where("posts.id = ?", postID).
		Take(&sp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Post{}, models.ErrNotFound
	}
	if err != nil {
		return models.Post{}, err
	}
	return sp.toModel(), nil
}

func (r *Repository) CreatePost(row models.PostRow, viewerID int64) (models.Post, error) {
	now := time.Now().Unix()
	row.CreatedAt = now
	row.UpdatedAt = now
	if err := r.DB.Create(&row).Error; err != nil {
		return models.Post{}, err
	}
	return r.GetPostViewByID(row.ID, viewerID)
}

func (r *Repository) UpdatePost(postID int64, updates models.PostRow, viewerID int64) (models.Post, error) {
	now := time.Now().Unix()
	res := r.DB.Model(&models.PostRow{}).
		Where("id = ?", postID).
		Updates(map[string]any{
			"kind":           updates.Kind,
			"title":          updates.Title,
			"title_search":   updates.TitleSearch,
			"subject":        updates.Subject,
			"subject_search": updates.SubjectSearch,
			"content":        updates.Content,
			"updated_at":     now,
		})
	if res.Error != nil {
		return models.Post{}, res.Error
	}
	if res.RowsAffected == 0 {
		return models.Post{}, models.ErrNotFound
	}
	return r.GetPostViewByID(postID, viewerID)
}

func (r *Repository) DeletePost(postID int64) error {
	res := r.DB.Where("id = ?", postID).Delete(&models.PostRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (r *Repository) AddLike(userID, postID int64) error {
	like := models.Like{
		UserID: userID,
		PostID: postID,
	}
	return r.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&like).Error
}

func (r *Repository) RemoveLike(userID, postID int64) error {
	return r.DB.Where("user_id = ? AND post_id = ?", userID, postID).
		Delete(&models.Like{}).Error
}

func (r *Repository) ListPublicPosts(viewerID int64, filter PostQueryFilter) ([]models.Post, int, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		return db.Where("u.visibility = 'public' AND u.profile_complete = 1")
	}
	return r.listPostsWithScope(scope, viewerID, filter)
}

func (r *Repository) ListUserPosts(authorID int64, viewerID int64, filter PostQueryFilter) ([]models.Post, int, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		return db.Where("posts.author_id = ?", authorID)
	}
	return r.listPostsWithScope(scope, viewerID, filter)
}

func (r *Repository) ListFeedPosts(followerID int64, filter PostQueryFilter) ([]models.Post, int, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		return db.Where(
			"EXISTS (SELECT 1 FROM follows f WHERE f.follower_id = ? AND f.followed_id = posts.author_id AND f.status = 'accepted')",
			followerID,
		)
	}
	return r.listPostsWithScope(scope, followerID, filter)
}

func (r *Repository) ListPublicSubjects(limit int) ([]models.SubjectStat, error) {
	items := []models.SubjectStat{}
	err := r.DB.Table("posts").
		Select("MIN(posts.subject) AS subject, COUNT(*) AS posts_count").
		Joins("JOIN users u ON u.id = posts.author_id").
		Where("u.visibility = 'public' AND u.profile_complete = 1 AND posts.subject_search != ''").
		Group("posts.subject_search").
		Order("posts_count DESC, posts.subject_search ASC").
		Limit(limit).
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.SubjectStat{}
	}
	return items, nil
}

func (r *Repository) postSelectBase(viewerID int64) *gorm.DB {
	selectCols := `
		posts.id,
		posts.kind,
		posts.title,
		posts.subject,
		posts.content,
		posts.created_at,
		posts.updated_at,
		u.id AS author_id,
		u.full_name AS author_full_name,
		u.bio AS author_bio,
		u.avatar_url AS author_avatar_url,
		(SELECT COUNT(*) FROM likes l WHERE l.post_id = posts.id) AS likes_count,
		CASE WHEN ? > 0 AND EXISTS (SELECT 1 FROM likes ml WHERE ml.post_id = posts.id AND ml.user_id = ?) THEN 1 ELSE 0 END AS liked_by_me_int
	`
	return r.DB.Table("posts").
		Select(selectCols, viewerID, viewerID).
		Joins("JOIN users u ON u.id = posts.author_id")
}

func (r *Repository) listPostsWithScope(
	scope func(*gorm.DB) *gorm.DB,
	viewerID int64,
	filter PostQueryFilter,
) ([]models.Post, int, error) {
	countQuery := r.DB.Table("posts").Joins("JOIN users u ON u.id = posts.author_id")
	countQuery = scope(countQuery)
	countQuery = applyPostFilters(countQuery, filter)

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := r.postSelectBase(viewerID)
	dataQuery = scope(dataQuery)
	dataQuery = applyPostFilters(dataQuery, filter)

	offset := (filter.Page - 1) * filter.Limit
	var rows []scannedPost
	err := dataQuery.Order(postOrderClause(filter.Sort)).
		Limit(filter.Limit).
		Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	posts := make([]models.Post, 0, len(rows))
	for _, row := range rows {
		posts = append(posts, row.toModel())
	}
	return posts, int(total), nil
}

func applyPostFilters(db *gorm.DB, filter PostQueryFilter) *gorm.DB {
	if filter.NormalizedQuery != "" {
		pattern := "%" + escapeLike(filter.NormalizedQuery) + "%"
		db = db.Where("posts.title_search LIKE ? ESCAPE '\\'", pattern)
	}
	if filter.Kind != "" {
		db = db.Where("posts.kind = ?", filter.Kind)
	}
	if filter.NormalizedSubject != "" {
		db = db.Where("posts.subject_search = ?", filter.NormalizedSubject)
	}
	return db
}

func postOrderClause(sortBy string) string {
	switch sortBy {
	case "oldest":
		return "posts.created_at ASC, posts.id ASC"
	case "updated":
		return "posts.updated_at DESC, posts.id DESC"
	case "popular":
		return "likes_count DESC, posts.created_at DESC, posts.id DESC"
	case "title":
		return "posts.title_search ASC, posts.id ASC"
	default:
		return "posts.created_at DESC, posts.id DESC"
	}
}
