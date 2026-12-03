package model

type Banks struct {
	Id       int        `gorm:"primaryKey"`
	Name     string     `gorm:"size:150;not null"`
	Accounts []Accounts `gorm:"foreignKey:BankId"`
	AuditableEntity
}
