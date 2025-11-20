package service

import (
    "errors"

    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/app/utils"
    "golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
    GetUserByUsername(username string) (*model.User, error)
}

func LoginLogic(username, password string, repo UserRepository) (string, *model.User, error) {
    // Validasi input
    if username == "" || password == "" {
        return "", nil, errors.New("username dan password wajib diisi")
    }

    // Ambil user
    user, err := repo.GetUserByUsername(username)
    if err != nil {
        return "", nil, errors.New("username atau password salah")
    }

    // Cek password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        return "", nil, errors.New("username atau password salah")
    }

    // Generate token
    token, err := utils.GenerateToken(*user)
    if err != nil {
        return "", nil, errors.New("gagal membuat token")
    }

    return token, user, nil
}
