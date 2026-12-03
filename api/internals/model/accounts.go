package model

type Accounts struct {
	Id     int `gorm:"primaryKey"`
	UserId int `gorm:"not null"`
	BankId int `gorm:"not null"`
	AuditableEntity

	Bank Banks `gorm:"foreignKey:BankId;references:Id"`
	User Users `gorm:"foreignKey:UserId;references:Id"`
}
