package users

import "github.com/jackc/pgx/v5/pgtype"

type UpdateUserRequest struct {
	FirstName string      `gorm:"size:150;not null"`
	LastName  string      `gorm:"size:150;not null"`
	BirthDate pgtype.Date `gorm:"type:date;not null" swaggertype:"string" format:"date" example:"yyyy-mm-dd"`
}
