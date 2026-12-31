package repository

import "errors"

// ErrNotFound は 対象の行がないことを表す。
var ErrNotFound = errors.New("not found")

// ErrAlreadyExists は PRIMARY KEYかUNIQUE KEYが、既にある行と重複することを表す。
var ErrAlreadyExists = errors.New("already exists")
