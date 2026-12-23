package models

import "errors"

var (
	ErrNotFound  = errors.New("resursa nu exista")
	ErrDuplicate = errors.New("resursa exista deja")
	ErrForbidden = errors.New("acces interzis")
	ErrInvalid   = errors.New("date invalide")
	ErrTooLarge  = errors.New("fisier prea mare")
	ErrMediaType = errors.New("tip de fisier nepermis")

	ErrNotMember       = errors.New("nu faci parte din grup")
	ErrNotListed       = errors.New("studentul nu este in aceasta lista")
	ErrModeratorLeave  = errors.New("moderatorul nu poate parasi grupul")
	ErrModeratorRemove = errors.New("moderatorul nu poate fi eliminat")
)

type InvalidError struct {
	Message string
}

func (e InvalidError) Error() string {
	return e.Message
}

func (e InvalidError) Is(target error) bool {
	return target == ErrInvalid
}

func Invalid(message string) error {
	return InvalidError{Message: message}
}
