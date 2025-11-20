package service

import (
    "errors"
    "TUGAS_CRUD/app/model"
)

type AlumniRepository interface {
    GetAllAlumni() ([]model.Alumni, error)
    GetAlumniByID(id int) (model.Alumni, error)
    CreateAlumni(a *model.Alumni) error
    UpdateAlumni(id int, a *model.Alumni) error
    DeleteAlumni(id int) error
    CountAlumniByTahun(tahun int) (int, error)
}

type AlumniLogic struct {
    repo AlumniRepository
}

func NewAlumniLogic(repo AlumniRepository) *AlumniLogic {
    return &AlumniLogic{repo: repo}
}

func (l *AlumniLogic) ValidateCreate(a *model.Alumni) error {
    if a.Nama == "" {
        return errors.New("nama wajib diisi")
    }
    return nil
}

func (l *AlumniLogic) ValidateUpdate(a *model.Alumni) error {
    if a.Nama == "" {
        return errors.New("nama wajib diisi")
    }
    return nil
}

func (l *AlumniLogic) GetAll() ([]model.Alumni, error) {
    return l.repo.GetAllAlumni()
}

func (l *AlumniLogic) GetByID(id int) (model.Alumni, error) {
    if id <= 0 {
        return model.Alumni{}, errors.New("id tidak valid")
    }
    return l.repo.GetAlumniByID(id)
}
