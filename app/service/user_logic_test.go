package service

import (
    "testing"
    "golang.org/x/crypto/bcrypt"

    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/app/mocks"
)

func TestLoginLogic(t *testing.T) {
    repo := mocks.NewMockUserRepository()

    // Buat password hash
    hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

    // Tambahkan user mock
    repo.Users["john"] = &model.User{
        Username: "john",
        Password: string(hashed),
        Role:     "admin",
    }

    tests := []struct {
        name     string
        username string
        password string
        wantErr  bool
        errMsg   string
    }{
        {"Valid Login", "john", "password123", false, ""},
        {"Wrong Password", "john", "salahpass", true, "username atau password salah"},
        {"Username Not Found", "unknown", "password123", true, "username atau password salah"},
        {"Empty Username", "", "abc", true, "username dan password wajib diisi"},
        {"Empty Password", "john", "", true, "username dan password wajib diisi"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            token, user, err := LoginLogic(tt.username, tt.password, repo)

            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr = %v", err, tt.wantErr)
                return
            }

            if tt.wantErr && err.Error() != tt.errMsg {
                t.Errorf("expected error '%v', got '%v'", tt.errMsg, err.Error())
            }

            if !tt.wantErr {
                if token == "" {
                    t.Errorf("expected token, got empty string")
                }
                if user == nil {
                    t.Errorf("expected user, got nil")
                }
            }
        })
    }
}
