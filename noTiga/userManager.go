package noTiga

import (
	"errors"
	"fmt"
)

type User struct {
	Id   int
	Name string
}

type UserManager struct {
	users map[int]*User
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int]*User),
	}
}

// add user
func (u *UserManager) AddUser(user *User) error {
	if _, exists := u.users[user.Id]; exists {
		return fmt.Errorf("user dengan ID %d sudah terdaftar", user.Id)
	}
	u.users[user.Id] = user
	return nil
}

// get user
func (u *UserManager) GetUser(id int) (*User, error) {
	if user, exists := u.users[id]; exists {
		return user, nil
	}
	return nil, errors.New("user tidak ditemukan")
}
