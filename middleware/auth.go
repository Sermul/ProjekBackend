package middleware

import (
    "TUGAS_CRUD/app/utils"
    "github.com/gofiber/fiber/v2"
)

// ✅ Middleware utama untuk validasi JWT dan role
func JWTProtected(role string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        auth := c.Get("Authorization")
        if auth == "" {
            return c.Status(401).JSON(fiber.Map{"error": "Token tidak ditemukan"})
        }

        token := auth[len("Bearer "):]
        claims, err := utils.ValidateToken(token)
        if err != nil {
            return c.Status(401).JSON(fiber.Map{"error": "Token tidak valid atau expired"})
        }

        // simpan user info ke context
        c.Locals("user_id", claims.UserID)
        c.Locals("username", claims.Username)
        c.Locals("role", claims.Role)
        if claims.AlumniID != nil {
    c.Locals("alumni_id", *claims.AlumniID) // ambil nilainya (bukan pointer)
} else {
    c.Locals("alumni_id", 0) // fallback aman kalau nil
}


        // cek role kalau dibutuhkan
        if role != "" && claims.Role != role {
            return c.Status(403).JSON(fiber.Map{"error": "Tidak punya akses"})
        }

        return c.Next()
    }
}

// ✅ Middleware tambahan untuk menentukan action pekerjaan (softdelete, restore, harddelete)
func PekerjaanActionMiddleware(c *fiber.Ctx) error {
    auth := c.Get("Authorization")
    if auth == "" {
        return c.Status(401).JSON(fiber.Map{"error": "Token tidak ditemukan"})
    }

    token := auth[len("Bearer "):]
    claims, err := utils.ValidateToken(token)
    if err != nil {
        return c.Status(401).JSON(fiber.Map{"error": "Token tidak valid atau expired"})
    }

    // Simpan user info ke context
    c.Locals("user_id", claims.UserID)
    c.Locals("username", claims.Username)
    c.Locals("role", claims.Role)
    c.Locals("alumni_id", claims.AlumniID)

    // Ambil action dari query ?action=softdelete
    action := c.Query("action")
    if action == "" {
        var body map[string]string
        if err := c.BodyParser(&body); err == nil {
            action = body["action"]
        }
    }

    if action == "" {
        return c.Status(400).JSON(fiber.Map{"error": "Parameter 'action' wajib diisi (softdelete, restore, harddelete, trash)"})
    }

    // Simpan action ke context
    c.Locals("action", action)

    // Role validation
    switch claims.Role {
    case "admin":
        return c.Next()
    case "user":
        if action != "softdelete" && action != "restore" && action != "harddelete" && action != "trash" {
            return c.Status(403).JSON(fiber.Map{"error": "User tidak boleh melakukan aksi ini"})
        }
        return c.Next()
    default:
        return c.Status(403).JSON(fiber.Map{"error": "Role tidak dikenali"})
    }
}
