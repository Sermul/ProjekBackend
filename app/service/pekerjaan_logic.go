package service

import (
    "context"
    "errors"
    "TUGAS_CRUD/app/model"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type PekerjaanRepository interface {
    CreatePekerjaanMongo(data *model.PekerjaanMongo) error
    GetAllPekerjaanMongo() ([]model.PekerjaanMongo, error)
    GetPekerjaanByIDMongo(id string) (*model.PekerjaanMongo, error)
    GetPekerjaanByAlumniIDMongo(alumniID string) ([]model.PekerjaanMongo, error)
    UpdatePekerjaanMongo(id primitive.ObjectID, data *model.PekerjaanMongo) error
    DeletePekerjaanMongo(id string) error
}

type PekerjaanService struct {
    repo PekerjaanRepository
}

func NewPekerjaanService(repo PekerjaanRepository) *PekerjaanService {
    return &PekerjaanService{repo: repo}
}

// ==========================
// CREATE
// ==========================
func (s *PekerjaanService) CreatePekerjaan(ctx context.Context, p *model.PekerjaanMongo) error {

    if p.NamaPerusahaan == "" {
        return errors.New("nama perusahaan wajib diisi")
    }

    if p.PosisiJabatan == "" {
        return errors.New("posisi jabatan wajib diisi")
    }

    return s.repo.CreatePekerjaanMongo(p)
}

// ==========================
// GET BY ID
// ==========================
func (s *PekerjaanService) GetPekerjaanByID(ctx context.Context, id string) (*model.PekerjaanMongo, error) {
    if id == "" {
        return nil, errors.New("id tidak boleh kosong")
    }
    return s.repo.GetPekerjaanByIDMongo(id)
}

// ==========================
// GET ALL
// ==========================
func (s *PekerjaanService) GetAllPekerjaan(ctx context.Context) ([]model.PekerjaanMongo, error) {
    return s.repo.GetAllPekerjaanMongo()
}

// ==========================
// GET BY ALUMNI
// ==========================
func (s *PekerjaanService) GetPekerjaanByAlumni(ctx context.Context, alumniID string) ([]model.PekerjaanMongo, error) {
    if alumniID == "" {
        return nil, errors.New("alumniID kosong")
    }
    return s.repo.GetPekerjaanByAlumniIDMongo(alumniID)
}

// ==========================
// UPDATE
// ==========================
func (s *PekerjaanService) UpdatePekerjaan(ctx context.Context, id string, p *model.PekerjaanMongo) error {
    if id == "" {
        return errors.New("id tidak valid")
    }
    objID, err := primitive.ObjectIDFromHex(id)
    if err != nil {
        return errors.New("format ID tidak valid")
    }
    return s.repo.UpdatePekerjaanMongo(objID, p)
}

// ==========================
// DELETE
// ==========================
func (s *PekerjaanService) DeletePekerjaan(ctx context.Context, id string) error {
    if id == "" {
        return errors.New("id tidak valid")
    }
    return s.repo.DeletePekerjaanMongo(id)
}
