package service

import (
    "golang.org/x/crypto/bcrypt"

    "TUGAS_CRUD/app/model"
    "TUGAS_CRUD/app/repository"
    "TUGAS_CRUD/app/utils" // ✅ kita pakai utils untuk hashing & JWT
    "github.com/gofiber/fiber/v2"
 
)

func LoginService(c *fiber.Ctx) error {
    // ✅ Struct untuk menerima input dari Postman (username & password)
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }

    // ✅ Parse body request → jika gagal (tidak sesuai format JSON)
    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
    }

    // ✅ Ambil user dari database berdasarkan username
    user, err := repository.GetUserByUsername(req.Username)
    if err != nil {
        // Kalau username tidak ditemukan → langsung return error 401
        return c.Status(401).JSON(fiber.Map{"error": "Username atau password salah"})
    }

   if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
    return c.Status(401).JSON(fiber.Map{"error": "Username atau password salah"})
}


    // ✅ Kalau username & password benar → generate JWT token
    token, err := utils.GenerateToken(model.User{
    ID:        user.ID,
    Username:  user.Username,
    Role:      user.Role,
    AlumniID:  user.AlumniID, // ✅ tambahkan baris ini
})
    if err != nil {
        // Jika gagal membuat token → kirim error 500
        return c.Status(500).JSON(fiber.Map{"error": "Gagal membuat token"})
    }

    // ✅ Kirim response ke client: token + username + role
    return c.JSON(fiber.Map{
        "token":    token,
        "username": user.Username,
        "role":     user.Role,
    })
}
