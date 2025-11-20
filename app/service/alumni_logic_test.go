package service

import (
    "errors"
    "testing"
    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/app/mocks"
)

func TestGetByID(t *testing.T) {

    tests := []struct {
        name     string
        mockFunc func(id int) (model.Alumni, error)
        inputID  int
        wantErr  bool
    }{
        {
            name: "berhasil ambil data",
            mockFunc: func(id int) (model.Alumni, error) {
                return model.Alumni{ID: 1, Nama: "Seri"}, nil
            },
            inputID: 1,
            wantErr: false,
        },
        {
            name: "ID invalid harus error",
            mockFunc: func(id int) (model.Alumni, error) {
                return model.Alumni{}, nil
            },
            inputID: 0,
            wantErr: true,
        },
        {
            name: "data tidak ditemukan",
            mockFunc: func(id int) (model.Alumni, error) {
                return model.Alumni{}, errors.New("not found")
            },
            inputID: 9,
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {

            mockRepo := &mocks.AlumniRepositoryMock{
                GetByIDFunc: tt.mockFunc,
            }

            logic := NewAlumniLogic(mockRepo)

            _, err := logic.GetByID(tt.inputID)

            if tt.wantErr && err == nil {
                t.Errorf("seharusnya error, tapi tidak error")
            }

            if !tt.wantErr && err != nil {
                t.Errorf("tidak mengharapkan error, tapi error: %v", err)
            }
        })
    }
}
