package banks

import "example.com/goal/api/internals/model"

type BankResponse struct {
	Id   int
	Name string
	model.AuditableEntity
}
