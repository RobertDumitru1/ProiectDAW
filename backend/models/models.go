package models

import "encoding/json"

type User struct {
	ID              int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Email           string `gorm:"column:email"`
	PasswordHash    string `gorm:"column:password_hash"`
	Role            string `gorm:"column:role"`
	FullName        string `gorm:"column:full_name"`
	NameSearch      string `gorm:"column:name_search"`
	Bio             string `gorm:"column:bio"`
	AvatarURL       string `gorm:"column:avatar_url"`
	Faculty         string `gorm:"column:faculty"`
	FacultySearch   string `gorm:"column:faculty_search"`
	StudyYear       *int   `gorm:"column:study_year"`
	Visibility      string `gorm:"column:visibility"`
	ProfileComplete bool   `gorm:"column:profile_complete"`
	CreatedAt       int64  `gorm:"column:created_at"`
}

func (User) TableName() string {
	return "users"
}

type Session struct {
	TokenHash string `gorm:"column:token_hash;primaryKey"`
	UserID    int64  `gorm:"column:user_id"`
	ExpiresAt int64  `gorm:"column:expires_at"`
	CreatedAt int64  `gorm:"column:created_at"`
}

func (Session) TableName() string {
	return "sessions"
}

type Follow struct {
	FollowerID int64  `gorm:"column:follower_id;primaryKey"`
	FollowedID int64  `gorm:"column:followed_id;primaryKey"`
	Status     string `gorm:"column:status"`
	CreatedAt  int64  `gorm:"column:created_at"`
}

func (Follow) TableName() string {
	return "follows"
}

type PostRow struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement"`
	AuthorID      int64  `gorm:"column:author_id"`
	Kind          string `gorm:"column:kind"`
	Title         string `gorm:"column:title"`
	TitleSearch   string `gorm:"column:title_search"`
	Subject       string `gorm:"column:subject"`
	SubjectSearch string `gorm:"column:subject_search"`
	Content       string `gorm:"column:content"`
	CreatedAt     int64  `gorm:"column:created_at"`
	UpdatedAt     int64  `gorm:"column:updated_at"`
}

func (PostRow) TableName() string {
	return "posts"
}

type Like struct {
	UserID int64 `gorm:"column:user_id;primaryKey"`
	PostID int64 `gorm:"column:post_id;primaryKey"`
}

func (Like) TableName() string {
	return "likes"
}

type GroupRow struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ModeratorID   int64  `gorm:"column:moderator_id"`
	Name          string `gorm:"column:name"`
	NameSearch    string `gorm:"column:name_search"`
	Subject       string `gorm:"column:subject"`
	SubjectSearch string `gorm:"column:subject_search"`
	Description   string `gorm:"column:description"`
	CreatedAt     int64  `gorm:"column:created_at"`
	UpdatedAt     int64  `gorm:"column:updated_at"`
}

func (GroupRow) TableName() string {
	return "study_groups"
}

type GroupMember struct {
	GroupID   int64  `gorm:"column:group_id;primaryKey"`
	UserID    int64  `gorm:"column:user_id;primaryKey"`
	Status    string `gorm:"column:status"`
	CreatedAt int64  `gorm:"column:created_at"`
}

func (GroupMember) TableName() string {
	return "group_members"
}

type UserBrief struct {
	ID        int64  `json:"id"`
	FullName  string `json:"full_name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}

func (u User) Brief() UserBrief {
	return UserBrief{
		ID:        u.ID,
		FullName:  u.FullName,
		Bio:       u.Bio,
		AvatarURL: u.AvatarURL,
	}
}

type GroupBrief struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Subject string `json:"subject"`
}

type SubjectStat struct {
	Subject    string `json:"subject"`
	PostsCount int    `json:"posts_count"`
}

type Me struct {
	ID              int64  `json:"id"`
	FullName        string `json:"full_name"`
	Bio             string `json:"bio"`
	AvatarURL       string `json:"avatar_url"`
	Email           string `json:"email"`
	Role            string `json:"role"`
	Faculty         string `json:"faculty"`
	StudyYear       *int   `json:"study_year"`
	Visibility      string `json:"visibility"`
	ProfileComplete bool   `json:"profile_complete"`
	PendingRequests int    `json:"pending_requests"`
}

type AdminUser struct {
	Me
	CreatedAt int64 `json:"created_at"`
}

type UserProfile struct {
	ID             int64
	FullName       string
	Bio            string
	AvatarURL      string
	Visibility     string
	Relation       string
	Full           bool
	Faculty        string
	StudyYear      int
	FollowersCount int
	FollowingCount int
	PostsCount     int
	Groups         []GroupBrief
}

type userBaseJSON struct {
	ID         int64  `json:"id"`
	FullName   string `json:"full_name"`
	Bio        string `json:"bio"`
	AvatarURL  string `json:"avatar_url"`
	Visibility string `json:"visibility"`
	Relation   string `json:"relation"`
	Full       bool   `json:"full"`
}

type userFullJSON struct {
	userBaseJSON
	Faculty        string       `json:"faculty"`
	StudyYear      int          `json:"study_year"`
	FollowersCount int          `json:"followers_count"`
	FollowingCount int          `json:"following_count"`
	PostsCount     int          `json:"posts_count"`
	Groups         []GroupBrief `json:"groups"`
}

func (u UserProfile) MarshalJSON() ([]byte, error) {
	base := userBaseJSON{
		ID:         u.ID,
		FullName:   u.FullName,
		Bio:        u.Bio,
		AvatarURL:  u.AvatarURL,
		Visibility: u.Visibility,
		Relation:   u.Relation,
		Full:       u.Full,
	}
	if !u.Full {
		return json.Marshal(base)
	}

	groups := u.Groups
	if groups == nil {
		groups = []GroupBrief{}
	}
	return json.Marshal(userFullJSON{
		userBaseJSON:   base,
		Faculty:        u.Faculty,
		StudyYear:      u.StudyYear,
		FollowersCount: u.FollowersCount,
		FollowingCount: u.FollowingCount,
		PostsCount:     u.PostsCount,
		Groups:         groups,
	})
}

type Post struct {
	ID         int64     `json:"id"`
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	Subject    string    `json:"subject"`
	Content    string    `json:"content"`
	CreatedAt  int64     `json:"created_at"`
	UpdatedAt  int64     `json:"updated_at,omitempty"`
	Author     UserBrief `json:"author"`
	LikesCount int       `json:"likes_count"`
	LikedByMe  bool      `json:"liked_by_me"`
}

type Group struct {
	ID           int64       `json:"id"`
	Name         string      `json:"name"`
	Subject      string      `json:"subject"`
	Description  string      `json:"description"`
	CreatedAt    int64       `json:"created_at"`
	UpdatedAt    int64       `json:"updated_at,omitempty"`
	Moderator    UserBrief   `json:"moderator"`
	MembersCount int         `json:"members_count"`
	MyStatus     string      `json:"my_status"`
	Members      []UserBrief `json:"members,omitempty"`
}

type PageResponse struct {
	Items any `json:"items"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type ListParams struct {
	Page  int
	Limit int
	Sort  string
}

type UserSearchInput struct {
	Query     string
	Faculty   string
	StudyYear string
	ListParams
}

type PostFilterInput struct {
	Query   string
	Kind    string
	Subject string
	ListParams
}

type AuthInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ProfileInput struct {
	Email      *string `json:"email"`
	FullName   string  `json:"full_name"`
	Bio        string  `json:"bio"`
	Faculty    string  `json:"faculty"`
	StudyYear  int     `json:"study_year"`
	Visibility string  `json:"visibility"`
}

type PostInput struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Subject string `json:"subject"`
	Content string `json:"content"`
}

type GroupInput struct {
	Name        string `json:"name"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
}
