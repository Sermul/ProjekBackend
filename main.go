package main

import (
	"TUGAS_CRUD/app/repository"
	"TUGAS_CRUD/app/service"
	"TUGAS_CRUD/database"
	"TUGAS_CRUD/route"
	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/arsmn/fiber-swagger/v2"
	_ "TUGAS_CRUD/docs" 
)


// =====================================================
// 🔹 Anotasi Swagger Global (HARUS di atas func main)
// =====================================================
// @title TUGAS CRUD API
// @version 1.0
// @description API untuk mengelola data Alumni, Pekerjaan, dan User dengan MongoDB
// @host localhost:3000
// @BasePath /api/v1
// @schemes http
// =====================================================
func main() {
	// ✅ Koneksi ke PostgreSQL (yang lama tetap dipakai)
	database.ConnectDB()

	// ✅ Koneksi ke MongoDB (baru)
	database.ConnectMongo()

	// 🔹 Ambil instance database MongoDB
	mongoDB := database.GetMongoDB()

	// 🔹 Inisialisasi koleksi upload file di MongoDB
	service.InitFileCollection(mongoDB)

	// 🔹 Inisialisasi koleksi pekerjaan (kalau masih dipakai)
	repository.InitPekerjaanCollection()

	app := fiber.New()

	app.Get("/swagger/*", fiberSwagger.HandlerDefault)


	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Server + DB Alumni + MongoDB ready 🚀")
	})

	// 🔹 Setup route upload file dan route lainnya
	route.UploadRoute(app)
	route.SetupRoutes(app)

	app.Listen(":3000")
}
