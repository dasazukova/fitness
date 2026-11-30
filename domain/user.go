package domain

type User struct {
	UserId       int
	Login        string
	PasswordHash string
	UserName     string
	Role         string
}
