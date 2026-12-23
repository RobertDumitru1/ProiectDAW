package seed

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gorm.io/gorm"

	"studyhub/models"
	"studyhub/repository"
	"studyhub/services"
)

const Password = "parola123"

var ErrAlreadySeeded = errors.New("datele demo exista deja")

//go:embed data.json
var rawData []byte

type demoData struct {
	Users []struct {
		Email      string   `json:"email"`
		FullName   string   `json:"full_name"`
		Bio        string   `json:"bio"`
		Faculty    string   `json:"faculty"`
		StudyYear  int      `json:"study_year"`
		Visibility string   `json:"visibility"`
		Age        int64    `json:"age"`
		Portrait   portrait `json:"portrait"`
	} `json:"users"`
	Follows []struct {
		From   string `json:"from"`
		To     string `json:"to"`
		Status string `json:"status"`
		Age    int64  `json:"age"`
	} `json:"follows"`
	Posts []struct {
		Author  string   `json:"author"`
		Kind    string   `json:"kind"`
		Subject string   `json:"subject"`
		Title   string   `json:"title"`
		Content string   `json:"content"`
		Age     int64    `json:"age"`
		Likes   []string `json:"likes"`
	} `json:"posts"`
	Groups []struct {
		Moderator   string `json:"moderator"`
		Name        string `json:"name"`
		Subject     string `json:"subject"`
		Description string `json:"description"`
		Age         int64  `json:"age"`
		Members     []struct {
			Email  string `json:"email"`
			Status string `json:"status"`
		} `json:"members"`
	} `json:"groups"`
}

type seeder struct {
	db    *gorm.DB
	svc   *services.Services
	users map[string]*models.User
	now   int64
}

func Run(db *gorm.DB, uploadDir string) error {
	var data demoData
	if err := json.Unmarshal(rawData, &data); err != nil {
		return fmt.Errorf("citire date demo: %w", err)
	}

	users := map[string]*models.User{}
	err := db.Transaction(func(tx *gorm.DB) error {
		s := seeder{
			db:    tx,
			svc:   services.New(repository.New(tx), uploadDir, time.Hour),
			users: users,
			now:   time.Now().Unix(),
		}
		for _, step := range []func(demoData) error{s.addUsers, s.addFollows, s.addPosts, s.addGroups} {
			if err := step(data); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		for _, user := range users {
			_ = os.Remove(filepath.Join(uploadDir, filepath.Base(user.AvatarURL)))
		}
	}
	return err
}

func (s *seeder) addUsers(data demoData) error {
	for _, u := range data.Users {
		me, err := s.svc.Register(models.AuthInput{Email: u.Email, Password: Password})
		if errors.Is(err, models.ErrDuplicate) {
			return ErrAlreadySeeded
		}
		if err != nil {
			return fmt.Errorf("cont %s: %w", u.Email, err)
		}

		image, err := u.Portrait.encode()
		if err != nil {
			return fmt.Errorf("fotografie %s: %w", u.Email, err)
		}
		me, err = s.svc.UploadAvatar(&models.User{ID: me.ID}, image)
		if err != nil {
			return fmt.Errorf("fotografie %s: %w", u.Email, err)
		}
		s.users[u.Email] = &models.User{ID: me.ID, AvatarURL: me.AvatarURL}

		_, err = s.svc.UpdateProfile(me.ID, models.ProfileInput{
			FullName:   u.FullName,
			Bio:        u.Bio,
			Faculty:    u.Faculty,
			StudyYear:  u.StudyYear,
			Visibility: u.Visibility,
		})
		if err != nil {
			return fmt.Errorf("profil %s: %w", u.Email, err)
		}

		user, err := s.svc.Repo.GetUserByID(me.ID)
		if err != nil {
			return err
		}
		s.users[u.Email] = user

		err = s.db.Model(&models.User{}).
			Where("id = ?", user.ID).
			Update("created_at", s.now-u.Age).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) addFollows(data demoData) error {
	for _, f := range data.Follows {
		follower, followed := s.users[f.From], s.users[f.To]
		status, err := s.svc.FollowUser(follower, followed.ID)
		if err != nil {
			return fmt.Errorf("urmarire %s: %w", f.From, err)
		}
		if status == "pending" && f.Status == "accepted" {
			if err := s.svc.AcceptFollowRequest(followed, follower.ID); err != nil {
				return err
			}
		}

		err = s.db.Model(&models.Follow{}).
			Where("follower_id = ? AND followed_id = ?", follower.ID, followed.ID).
			Update("created_at", s.now-f.Age).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) addPosts(data demoData) error {
	for _, p := range data.Posts {
		post, err := s.svc.CreatePost(s.users[p.Author], models.PostInput{
			Kind:    p.Kind,
			Title:   p.Title,
			Subject: p.Subject,
			Content: p.Content,
		})
		if err != nil {
			return fmt.Errorf("postare %q: %w", p.Title, err)
		}

		for _, email := range p.Likes {
			if err := s.svc.LikePost(s.users[email], post.ID); err != nil {
				return fmt.Errorf("like %q: %w", p.Title, err)
			}
		}

		err = s.db.Model(&models.PostRow{}).
			Where("id = ?", post.ID).
			Updates(map[string]any{"created_at": s.now - p.Age, "updated_at": s.now - p.Age}).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) addGroups(data demoData) error {
	for _, g := range data.Groups {
		moderator := s.users[g.Moderator]
		group, err := s.svc.CreateGroup(moderator, models.GroupInput{
			Name:        g.Name,
			Subject:     g.Subject,
			Description: g.Description,
		})
		if err != nil {
			return fmt.Errorf("grup %q: %w", g.Name, err)
		}

		for _, m := range g.Members {
			user := s.users[m.Email]
			if err := s.svc.JoinGroup(user, group.ID); err != nil {
				return fmt.Errorf("membru %s: %w", m.Email, err)
			}
			if m.Status == "accepted" {
				if err := s.svc.AcceptGroupRequest(moderator, group.ID, user.ID); err != nil {
					return fmt.Errorf("membru %s: %w", m.Email, err)
				}
			}
		}

		err = s.db.Model(&models.GroupRow{}).
			Where("id = ?", group.ID).
			Updates(map[string]any{"created_at": s.now - g.Age, "updated_at": s.now - g.Age}).Error
		if err != nil {
			return err
		}
	}
	return nil
}
