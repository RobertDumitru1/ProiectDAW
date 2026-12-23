package models

import "errors"

var (
	ErrNotFound  = errors.New("resursa nu există")
	ErrDuplicate = errors.New("resursa există deja")
	ErrForbidden = errors.New("acces interzis")
	ErrInvalid   = errors.New("date invalide")
	ErrTooLarge  = errors.New("fișier prea mare")
	ErrMediaType = errors.New("tip de fișier nepermis")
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
