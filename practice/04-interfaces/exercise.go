package interfaces

import "errors"

var ErrUserNotFound = errors.New("user not found")

type User struct {
	ID   int
	Name string
}

type UserStore interface {
	Find(id int) (User, error)
}

type MemoryStore struct {
	Users map[int]User
}

func (s *MemoryStore) Find(id int) (User, error) {
	// TODO: 按 ID 查找用户。
	if s.Users == nil || len(s.Users) == 0 {
		return User{}, ErrUserNotFound
	}
	for _, user := range s.Users {
		if user.ID == id {
			return user, nil
		}
	}
	return User{}, ErrUserNotFound
}

type UserService struct {
	Store UserStore
}

func (s UserService) Name(id int) (string, error) {
	// TODO: 通过 Store 查询用户名字。
	res, err := s.Store.Find(id)
	if err != nil {
		return "", err
	}
	return res.Name, nil
}
