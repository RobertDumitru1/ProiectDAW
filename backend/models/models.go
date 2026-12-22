package models

import "encoding/json"

type User struct {
	ID              int64
	Email           string
	PasswordHash    string
	Role            string
	FullName        string
	NameSearch      string
	Bio             string
	AvatarURL       string
	Faculty         string
	StudyYear       *int
	Visibility      string
	ProfileComplete bool
	CreatedAt       int64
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

type AuthInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ProfileInput struct {
	FullName   string `json:"full_name"`
	Bio        string `json:"bio"`
	Faculty    string `json:"faculty"`
	StudyYear  int    `json:"study_year"`
	Visibility string `json:"visibility"`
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
