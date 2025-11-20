package service

import (
    "errors"
    "testing"
    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/app/mocks"
)

// Fungsi logic yang akan di-test
// (contoh yang kita buat sebelumnya)
func GetPekerjaanDetail(repo mocks.PekerjaanRepository, id string) (*model.PekerjaanMongo, error) {
    if id == "" {
        return nil, errors.New("id tidak boleh kosong")
    }
    return repo.GetByID(id)
}

func TestGetPekerjaanDetail(t *testing.T) {
    // Table-driven test
    tests := []struct {
        name        string
        mockFunc    func(id string) (*model.PekerjaanMongo, error)
        inputID     string
        wantErr     bool
    }{
        {
            name: "berhasil ambil data",
            mockFunc: func(id string) (*model.PekerjaanMongo, error) {
                return &model.PekerjaanMongo{
                    NamaPerusahaan: "Tokopedia",
                }, nil
            },
            inputID: "123",
            wantErr: false,
        },
        {
            name: "ID kosong harus error",
            mockFunc: func(id string) (*model.PekerjaanMongo, error) {
                return nil, nil
            },
            inputID: "",
            wantErr: true,
        },
        {
            name: "data tidak ditemukan",
            mockFunc: func(id string) (*model.PekerjaanMongo, error) {
                return nil, errors.New("not found")
            },
            inputID: "999",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {

            // A - ARRANGE (siapkan mock)
            mockRepo := &mocks.MockPekerjaanRepo{
                GetByIDFunc: tt.mockFunc,
            }

            // A - ACT (jalankan logic)
            _, err := GetPekerjaanDetail(mockRepo, tt.inputID)

            // A - ASSERT (cek hasil)
            if tt.wantErr && err == nil {
                t.Errorf("seharusnya error, tapi tidak error")
            }

            if !tt.wantErr && err != nil {
                t.Errorf("tidak mengharapkan error, tapi error: %v", err)
            }
        })
    }
}
