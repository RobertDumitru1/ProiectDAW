package models

import "encoding/json"

// User reprezintă rândul complet din tabela users (folosit intern în backend).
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

// UserBrief apare în liste, la autorul unei postări, la moderator și la membri.
type UserBrief struct {
	ID        int64  `json:"id"`
	FullName  string `json:"full_name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}

// Brief construiește rezumatul public de bază al unui utilizator.
func (u User) Brief() UserBrief {
	return UserBrief{
		ID:        u.ID,
		FullName:  u.FullName,
		Bio:       u.Bio,
		AvatarURL: u.AvatarURL,
	}
}

// GroupBrief este forma scurtă a unui grup afișată pe profilul complet al unui student.
type GroupBrief struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Subject string `json:"subject"`
}

// Me este răspunsul pentru utilizatorul autentificat curent (GET /me, login, register, profil).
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

// AdminUser apare în lista paginată din panoul de administrare (Me + created_at).
type AdminUser struct {
	Me
	CreatedAt int64 `json:"created_at"`
}

// UserProfile este profilul unui student văzut din exterior (GET /users/:id și căutare).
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

// MarshalJSON garantează că un profil privat neacceptat (Full == false)
// nu trimite niciodată câmpurile de la faculty în jos în răspunsul JSON.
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

// Post reprezintă un material de studiu publicat de un student.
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

// Group reprezintă un grup de studiu. Members apare doar la GET /groups/:id.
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

// PageResponse este forma comună a tuturor răspunsurilor paginate din API.
type PageResponse struct {
	Items any `json:"items"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// Structuri pentru corpul cererilor JSON primite de la client.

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
