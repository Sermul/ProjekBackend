package mocks

import (
    "errors"
    "TUGAS_CRUD/app/model"
)

type MockUserRepository struct {
    Users map[string]*model.User
}

func NewMockUserRepository() *MockUserRepository {
    return &MockUserRepository{
        Users: make(map[string]*model.User),
    }
}

func (m *MockUserRepository) GetUserByUsername(username string) (*model.User, error) {
    user, exists := m.Users[username]
    if !exists {
        return nil, errors.New("not found")
    }
    return user, nil
}
