package services

import (
	"strings"

	"studyhub/models"
	"studyhub/repository"
	"studyhub/textutil"
)

func (svc *Services) CreatePost(author *models.User, input models.PostInput) (models.Post, error) {
	row, err := validatePostInput(input)
	if err != nil {
		return models.Post{}, err
	}
	row.AuthorID = author.ID
	return svc.Repo.CreatePost(row, author.ID)
}

func (svc *Services) GetPost(viewer *models.User, postID int64) (models.Post, error) {
	row, err := svc.Repo.GetPostRowByID(postID)
	if err != nil {
		return models.Post{}, err
	}

	author, err := svc.Repo.GetUserByID(row.AuthorID)
	if err != nil {
		return models.Post{}, err
	}

	allowed, err := svc.CanViewProfile(viewer, author)
	if err != nil {
		return models.Post{}, err
	}
	if !allowed {
		return models.Post{}, models.ErrForbidden
	}

	var viewerID int64
	if viewer != nil {
		viewerID = viewer.ID
	}
	return svc.Repo.GetPostViewByID(postID, viewerID)
}

func (svc *Services) UpdatePost(actor *models.User, postID int64, input models.PostInput) (models.Post, error) {
	existing, err := svc.Repo.GetPostRowByID(postID)
	if err != nil {
		return models.Post{}, err
	}

	if existing.AuthorID != actor.ID && actor.Role != "admin" {
		return models.Post{}, models.ErrForbidden
	}

	cleanRow, err := validatePostInput(input)
	if err != nil {
		return models.Post{}, err
	}

	return svc.Repo.UpdatePost(postID, cleanRow, actor.ID)
}

func (svc *Services) DeletePost(actor *models.User, postID int64) error {
	existing, err := svc.Repo.GetPostRowByID(postID)
	if err != nil {
		return err
	}

	if existing.AuthorID != actor.ID && actor.Role != "admin" {
		return models.ErrForbidden
	}

	return svc.Repo.DeletePost(postID)
}

func (svc *Services) LikePost(actor *models.User, postID int64) error {
	if err := svc.ensureCanAccessPost(actor, postID); err != nil {
		return err
	}
	return svc.Repo.AddLike(actor.ID, postID)
}

func (svc *Services) UnlikePost(actor *models.User, postID int64) error {
	if err := svc.ensureCanAccessPost(actor, postID); err != nil {
		return err
	}
	return svc.Repo.RemoveLike(actor.ID, postID)
}

func (svc *Services) ListUserPosts(viewer *models.User, targetUserID int64, input models.PostFilterInput) ([]models.Post, int, error) {
	target, err := svc.Repo.GetUserByID(targetUserID)
	if err != nil {
		return nil, 0, err
	}
	if !target.ProfileComplete && target.Role != "admin" {
		return nil, 0, models.ErrNotFound
	}

	allowed, err := svc.CanViewProfile(viewer, target)
	if err != nil {
		return nil, 0, err
	}
	if !allowed {
		return nil, 0, models.ErrForbidden
	}

	queryFilter, err := buildPostQueryFilter(input)
	if err != nil {
		return nil, 0, err
	}

	var viewerID int64
	if viewer != nil {
		viewerID = viewer.ID
	}
	return svc.Repo.ListUserPosts(target.ID, viewerID, queryFilter)
}

func (svc *Services) ListFeed(viewer *models.User, input models.PostFilterInput) ([]models.Post, int, error) {
	queryFilter, err := buildPostQueryFilter(input)
	if err != nil {
		return nil, 0, err
	}
	return svc.Repo.ListFeedPosts(viewer.ID, queryFilter)
}

func (svc *Services) ListPublicPosts(viewer *models.User, input models.PostFilterInput) ([]models.Post, int, error) {
	queryFilter, err := buildPostQueryFilter(input)
	if err != nil {
		return nil, 0, err
	}

	var viewerID int64
	if viewer != nil {
		viewerID = viewer.ID
	}
	return svc.Repo.ListPublicPosts(viewerID, queryFilter)
}

func (svc *Services) ListPublicSubjects(limit int) ([]models.SubjectStat, error) {
	if limit < 1 || limit > 50 {
		return nil, models.Invalid("limita invalida")
	}
	return svc.Repo.ListPublicSubjects(limit)
}

func (svc *Services) ensureCanAccessPost(viewer *models.User, postID int64) error {
	row, err := svc.Repo.GetPostRowByID(postID)
	if err != nil {
		return err
	}
	author, err := svc.Repo.GetUserByID(row.AuthorID)
	if err != nil {
		return err
	}
	allowed, err := svc.CanViewProfile(viewer, author)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}
	return nil
}

func validatePostInput(input models.PostInput) (models.PostRow, error) {
	if !isValidPostKind(input.Kind) {
		return models.PostRow{}, models.Invalid("tip de material invalid")
	}

	title, errMsg := validateTextField(input.Title, "titlul", 3, 150)
	if errMsg != "" {
		return models.PostRow{}, models.Invalid(errMsg)
	}

	subject, errMsg := validateTextField(input.Subject, "materia", 2, 100)
	if errMsg != "" {
		return models.PostRow{}, models.Invalid(errMsg)
	}

	content, errMsg := validateTextField(input.Content, "continutul", 1, 10000)
	if errMsg != "" {
		return models.PostRow{}, models.Invalid(errMsg)
	}

	return models.PostRow{
		Kind:          input.Kind,
		Title:         title,
		TitleSearch:   textutil.Normalize(title),
		Subject:       subject,
		SubjectSearch: textutil.Normalize(subject),
		Content:       content,
	}, nil
}

func buildPostQueryFilter(input models.PostFilterInput) (repository.PostQueryFilter, error) {
	kind := strings.TrimSpace(input.Kind)
	if kind != "" && !isValidPostKind(kind) {
		return repository.PostQueryFilter{}, models.Invalid("tip de material invalid")
	}

	return repository.PostQueryFilter{
		NormalizedQuery:   textutil.Normalize(input.Query),
		Kind:              kind,
		NormalizedSubject: textutil.Normalize(input.Subject),
		Page:              input.Page,
		Limit:             input.Limit,
		Sort:              input.Sort,
	}, nil
}

func isValidPostKind(kind string) bool {
	return kind == "rezumat" || kind == "exercitiu" || kind == "explicatie"
}
