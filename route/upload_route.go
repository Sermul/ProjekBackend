package route

import (
	"TUGAS_CRUD/middleware"
	"TUGAS_CRUD/app/service"

	"github.com/gofiber/fiber/v2"
	"os"
)

func UploadRoute(app *fiber.App) {
	api := app.Group("/api/files", middleware.JWTProtected(os.Getenv("JWT_SECRET"))) // ✅ Wajib login

	api.Post("/upload", service.UploadFileService)            // Upload untuk dirinya sendiri (User & Admin)
	api.Post("/upload/:alumni_id", service.UploadFileService) // Admin upload untuk user lain

	api.Get("/", service.GetAllFilesService)                  // User: hanya data sendiri | Admin: semua data
	api.Get("/:id", service.GetFileByIDService)               // User: file sendiri | Admin: semua file

	api.Delete("/:id", service.DeleteFileService)             // User: hapus file sendiri | Admin: hapus semua
}

