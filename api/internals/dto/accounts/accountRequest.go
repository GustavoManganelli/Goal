package accounts

type AccountsRequest struct {
	UserId int `gorm:"not null"`
	BankId int `gorm:"not null"`
}
