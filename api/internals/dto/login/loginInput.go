package login

type LoginInput struct {
	Email    string `json:"Email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
