package dto

import "example.com/goal/backend/internals/model"

type BankResponse struct {
	Id       int
	Name     string
	model.AuditableEntity
}