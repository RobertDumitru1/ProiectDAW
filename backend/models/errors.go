package models

import "errors"

// Erori predefinite întoarse de stratul store și traduse în coduri HTTP de handlers.
var (
	ErrNotFound  = errors.New("resursa nu există")
	ErrDuplicate = errors.New("resursa există deja")
	ErrForbidden = errors.New("acces interzis")
)
