// Package data holds the actual storage and business logic -
// separate from controllers (which handle HTTP) and models
// (which just define data shapes). This keeps each file
// focused on one job.
package data

import (
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"

	"task_manager/models"
)

// UserService owns all user storage and user-related logic:
// creating accounts, hashing/checking passwords, and promoting
// users to admin. Using an in-memory map here, same pattern as
// your earlier projects - swap this for MongoDB later using
// the same approach from your persistence upgrade.
type UserService struct {
	mu     sync.Mutex
	users  map[int]models.User
	nextID int
}

func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

// CreateUser hashes the password before storing anything, and
// automatically makes the very first registered user an admin
// (per the task's requirement #5), since an empty system needs
// at least one admin to promote everyone else later.
func (s *UserService) CreateUser(username string, password string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if u.Username == username {
			return models.User{}, errors.New("username already taken")
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, errors.New("failed to hash password")
	}

	role := "user"
	if len(s.users) == 0 {
		role = "admin"
	}

	newUser := models.User{
		ID:           s.nextID,
		Username:     username,
		PasswordHash: string(hash),
		Role:         role,
	}
	s.users[newUser.ID] = newUser
	s.nextID++

	return newUser, nil
}

func (s *UserService) GetByUsername(username string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if u.Username == username {
			return u, nil
		}
	}
	return models.User{}, errors.New("user not found")
}

// CheckPassword compares a plain-text password against the
// stored hash. bcrypt.CompareHashAndPassword handles re-hashing
// the input internally and comparing safely - you never decrypt
// the stored hash, since bcrypt hashing is one-way by design.
func (s *UserService) CheckPassword(user models.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	return err == nil
}

func (s *UserService) PromoteToAdmin(userID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[userID]
	if !ok {
		return errors.New("user not found")
	}
	user.Role = "admin"
	s.users[userID] = user
	return nil
}
