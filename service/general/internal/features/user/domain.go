package user

import "time"

type Permission string
const (
	UserPermission      Permission = "user"
	ModeratorPermission Permission = "moderator"
	AdminPermission     Permission = "admin"
)

type Role string
const (
	UserRole      Role = "user"
	ModeratorRole Role = "moderator"
	AdminRole     Role = "admin"
)

type User struct {
	ID               uint64 `json:"id"`
	PublicUsername   string `json:"public_username"`
	PasswordHash     string `json:"-"`
	PrivateUsername  string `json:"private_username"`
	Role             Role   `json:"role"`
	Description      string `json:"description"`
	Email            string `json:"email"`
	CreatedAt        time.Time `json:"created_at"`
}

type UserView struct {
	ID              uint64 `json:"id"`
	PublicUsername  string `json:"public_username"`
	Description     string `json:"description"`
	CreatedAt       time.Time `json:"created_at"`

	PrivateUsername *string `json:"private_username"`
	Role            *Role   `json:"role"`
	Email           *string `json:"email"`
}

type CreateUserInput struct {
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
	Email        string `json:"email"`
}

type RegisterDTO struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	Email        string `json:"email"`
}

type LoginDTO struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisteredUser struct {
    ID   uint64
    Role Role
}