package model

import "errors"

// ErrInvalid is wrapped by every error of a malformed document, so a caller tells it apart with
// errors.Is.
var ErrInvalid = errors.New("invalid graphWriter document")
