package service

import "errors"

var ErrLessThan0 = errors.New("O ID não deve ser menor do que 0.")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUserNotFound = errors.New("user not found")
