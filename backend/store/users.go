package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"studyhub/models"
)

const userColumns = `
	id, email, password_hash, role, full_name, name_search,
	bio, avatar_url, faculty, study_year, visibility, profile_complete, created_at
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner rowScanner) (*models.User, error) {
	var u models.User
	var studyYear sql.NullInt64
	var completeInt int

	err := scanner.Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.FullName,
		&u.NameSearch,
		&u.Bio,
		&u.AvatarURL,
		&u.Faculty,
		&studyYear,
		&u.Visibility,
		&completeInt,
		&u.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if studyYear.Valid {
		year := int(studyYear.Int64)
		u.StudyYear = &year
	}
	u.ProfileComplete = completeInt == 1
	return &u, nil
}

// GetUserByID caută un utilizator după ID-ul său.
func (s *Store) GetUserByID(id int64) (*models.User, error) {
	row := s.DB.QueryRow(`SELECT `+userColumns+` FROM users WHERE id = ?`, id)
	return scanUser(row)
}

// GetUserByEmail caută un utilizator după adresa de email.
func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	row := s.DB.QueryRow(`SELECT `+userColumns+` FROM users WHERE email = ?`, email)
	return scanUser(row)
}

// CreateUser înregistrează un student nou cu profilul încă necompletat.
func (s *Store) CreateUser(email, passwordHash string) (*models.User, error) {
	var count int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, models.ErrDuplicate
	}

	now := time.Now().Unix()
	result, err := s.DB.Exec(
		`INSERT INTO users (email, password_hash, role, visibility, profile_complete, created_at)
		 VALUES (?, ?, 'student', 'public', 0, ?)`,
		email, passwordHash, now,
	)
	if err != nil {
		if strings.Contains(strings.ToUpper(err.Error()), "UNIQUE") {
			return nil, models.ErrDuplicate
		}
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetUserByID(id)
}

// EnsureAdmin creează sau actualizează contul de administrator configurat la pornirea serverului.
func (s *Store) EnsureAdmin(email, passwordHash string) error {
	existing, err := s.GetUserByEmail(email)
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return err
	}

	if existing != nil {
		_, err := s.DB.Exec(
			`UPDATE users SET password_hash = ?, role = 'admin' WHERE id = ?`,
			passwordHash, existing.ID,
		)
		return err
	}

	now := time.Now().Unix()
	_, err = s.DB.Exec(
		`INSERT INTO users (email, password_hash, role, full_name, name_search, visibility, profile_complete, created_at)
		 VALUES (?, ?, 'admin', 'Administrator', 'administrator', 'private', 0, ?)`,
		email, passwordHash, now,
	)
	return err
}

// BuildMe construiește structura Me cerută de frontend pentru utilizatorul autentificat.
func (s *Store) BuildMe(u *models.User) (models.Me, error) {
	var pending int
	err := s.DB.QueryRow(
		`SELECT COUNT(*) FROM follows WHERE followed_id = ? AND status = 'pending'`,
		u.ID,
	).Scan(&pending)
	if err != nil {
		return models.Me{}, err
	}

	return models.Me{
		ID:              u.ID,
		FullName:        u.FullName,
		Bio:             u.Bio,
		AvatarURL:       u.AvatarURL,
		Email:           u.Email,
		Role:            u.Role,
		Faculty:         u.Faculty,
		StudyYear:       u.StudyYear,
		Visibility:      u.Visibility,
		ProfileComplete: u.ProfileComplete,
		PendingRequests: pending,
	}, nil
}

// UpdateProfile salvează datele profilului într-o tranzacție.
// Dacă profilul trece de la privat la public, cererile de urmărire în așteptare devin acceptate.
func (s *Store) UpdateProfile(userID int64, input models.ProfileInput, nameSearch string) (*models.User, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var oldVisibility string
	var avatarURL string
	err = tx.QueryRow(
		`SELECT visibility, avatar_url FROM users WHERE id = ?`,
		userID,
	).Scan(&oldVisibility, &avatarURL)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	complete := 0
	if input.FullName != "" && input.Bio != "" && avatarURL != "" && input.Faculty != "" && input.StudyYear >= 1 && input.StudyYear <= 6 {
		complete = 1
	}

	_, err = tx.Exec(
		`UPDATE users
		 SET full_name = ?, name_search = ?, bio = ?, faculty = ?, study_year = ?, visibility = ?, profile_complete = ?
		 WHERE id = ?`,
		input.FullName, nameSearch, input.Bio, input.Faculty, input.StudyYear, input.Visibility, complete, userID,
	)
	if err != nil {
		return nil, err
	}

	if oldVisibility == "private" && input.Visibility == "public" {
		_, err = tx.Exec(
			`UPDATE follows SET status = 'accepted' WHERE followed_id = ? AND status = 'pending'`,
			userID,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.GetUserByID(userID)
}

// UpdateAvatar actualizează adresa fotografiei de profil și recalculează profile_complete.
func (s *Store) UpdateAvatar(userID int64, avatarURL string) (*models.User, error) {
	u, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	complete := 0
	if u.FullName != "" && u.Bio != "" && avatarURL != "" && u.Faculty != "" && u.StudyYear != nil {
		complete = 1
	}

	_, err = s.DB.Exec(
		`UPDATE users SET avatar_url = ?, profile_complete = ? WHERE id = ?`,
		avatarURL, complete, userID,
	)
	if err != nil {
		return nil, err
	}

	return s.GetUserByID(userID)
}
