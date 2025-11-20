package mocks

import (
    "TUGAS_CRUD/app/model"
)

type AlumniRepositoryMock struct {
    GetAllFunc       func() ([]model.Alumni, error)
    GetByIDFunc      func(id int) (model.Alumni, error)
    CreateFunc       func(a *model.Alumni) error
    UpdateFunc       func(id int, a *model.Alumni) error
    DeleteFunc       func(id int) error
    CountTahunFunc   func(tahun int) (int, error)
}

func (m *AlumniRepositoryMock) GetAllAlumni() ([]model.Alumni, error) {
    return m.GetAllFunc()
}

func (m *AlumniRepositoryMock) GetAlumniByID(id int) (model.Alumni, error) {
    return m.GetByIDFunc(id)
}

func (m *AlumniRepositoryMock) CreateAlumni(a *model.Alumni) error {
    return m.CreateFunc(a)
}

func (m *AlumniRepositoryMock) UpdateAlumni(id int, a *model.Alumni) error {
    return m.UpdateFunc(id, a)
}

func (m *AlumniRepositoryMock) DeleteAlumni(id int) error {
    return m.DeleteFunc(id)
}

func (m *AlumniRepositoryMock) CountAlumniByTahun(tahun int) (int, error) {
    return m.CountTahunFunc(tahun)
}
