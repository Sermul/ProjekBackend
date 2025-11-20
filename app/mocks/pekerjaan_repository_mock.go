package mocks

import (
    "TUGAS_CRUD/app/model"
)

// Interface repository yang akan di-mock
type PekerjaanRepository interface {
    GetByID(id string) (*model.PekerjaanMongo, error)
    Create(data *model.PekerjaanMongo) error
    Update(id string, data *model.PekerjaanMongo) error
    Delete(id string) error
}

// Struct mock
type MockPekerjaanRepo struct {
    GetByIDFunc func(id string) (*model.PekerjaanMongo, error)
    CreateFunc  func(data *model.PekerjaanMongo) error
    UpdateFunc  func(id string, data *model.PekerjaanMongo) error
    DeleteFunc  func(id string) error
}

// Implementasi mock method
func (m *MockPekerjaanRepo) GetByID(id string) (*model.PekerjaanMongo, error) {
    return m.GetByIDFunc(id)
}

func (m *MockPekerjaanRepo) Create(data *model.PekerjaanMongo) error {
    return m.CreateFunc(data)
}

func (m *MockPekerjaanRepo) Update(id string, data *model.PekerjaanMongo) error {
    return m.UpdateFunc(id, data)
}

func (m *MockPekerjaanRepo) Delete(id string) error {
    return m.DeleteFunc(id)
}
