package users

import "context"

type Repository interface {
	FindByID(context.Context, string) (*User, error)
	Create(context.Context, *User) error
}
