package models

import "errors"

var (
	ErrNotFound  = errors.New("resursa nu există")
	ErrDuplicate = errors.New("resursa există deja")
	ErrForbidden = errors.New("acces interzis")
)
