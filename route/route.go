package route

import (
	"TUGAS_CRUD/app/service"
	"github.com/gofiber/fiber/v2"
	"TUGAS_CRUD/middleware"
	//  "fmt" 
)

func SetupRoutes(app *fiber.App) {
	// Alumni
	// app.Get("/alumni", service.GetAlumniService)
	// app.Get("/alumni/:id", service.GetAlumniByIDService)
	// app.Post("/alumni", service.CreateAlumniService)
	// app.Put("/alumni/:id", service.UpdateAlumniService)
	// // app.Delete("/alumni/:id", service.DeleteAlumniService)
	// app.Get("/alumni/tahunmasuk/:tahun", service.CountAlumniByTahunService)
	app.Get("/tahunmasuk/:tahun", middleware.JWTProtected("admin"), service.CountAlumniByTahunService)

	// // Pekerjaan Alumni
	// app.Get("/pekerjaan_alumni", service.GetPekerjaanService)
	// app.Get("/pekerjaan_alumni/:id", service.GetPekerjaanByIDService)
	// app.Post("/pekerjaan_alumni", service.CreatePekerjaanService)
	// app.Put("/pekerjaan_alumni/:id", service.UpdatePekerjaanService)
	// app.Delete("/pekerjaan_alumni/:id", service.DeletePekerjaanService)

	// UNTUK LOGIN
	app.Post("/login", service.LoginService)

	app.Delete("/alumni/:id", middleware.JWTProtected("admin"), service.DeleteAlumniService) // ✅ HARUS BEGINI

	// ======================
	// ALUMNI (dengan token) — ❌ LAMA, dikomentari agar tidak bentrok
	// ======================
	/*
	alumni := app.Group("/alumni", middleware.JWTProtected(""))
	alumni.Get("/", service.GetAlumniService)
	alumni.Get("/:id", service.GetAlumniByIDService)
	alumni.Get("/tahunmasuk/:tahun", service.CountAlumniByTahunService)
	alumni.Post("/", middleware.JWTProtected("admin"), service.CreateAlumniService)
	alumni.Put("/:id", middleware.JWTProtected("admin"), service.UpdateAlumniService)
	alumni.Delete("/:id", middleware.JWTProtected("admin"), service.DeleteAlumniService)
	*/

	// ======================
	// PEKERJAAN ALUMNI (dengan token)
	// ======================
	// pekerjaan := app.Group("/pekerjaan_alumni", middleware.JWTProtected(""))
	// pekerjaan.Get("/", service.GetPekerjaanService)
	// pekerjaan.Get("/:id", service.GetPekerjaanByIDService)
	// pekerjaan.Get("/alumni/:alumni_id", middleware.JWTProtected("admin"), service.GetPekerjaanByAlumniIDService)
	// pekerjaan.Post("/", middleware.JWTProtected("admin"), service.CreatePekerjaanService)
	// pekerjaan.Put("/:id", middleware.JWTProtected("admin"), service.UpdatePekerjaanService)
	// pekerjaan.Delete("/:id", middleware.JWTProtected("admin"), service.DeletePekerjaanService)

	// ======================
	// 🔥 UNTUK MODUL 6 — ALUMNI PAGINATION
	// ======================
	alumni := app.Group("/alumni", middleware.JWTProtected(""))

	alumni.Get("/", service.GetAlumniPaginationService)
	alumni.Get("/:id", service.GetAlumniByIDService)
	alumni.Get("/tahunmasuk/:tahun", service.CountAlumniByTahunService)
	alumni.Post("/", middleware.JWTProtected("admin"), service.CreateAlumniService)
	alumni.Put("/:id", middleware.JWTProtected("admin"), service.UpdateAlumniService)
	alumni.Delete("/:id", middleware.JWTProtected("admin"), service.DeleteAlumniService)


	// ======================
    // PEKERJAAN ALUMNI (dengan token) — SUDAH MENDUKUNG PAGINATION
    // ======================
// PEKERJAAN ALUMNI (dengan token) — SUDAH MENDUKUNG PAGINATION
// ======================
// ======================
// PEKERJAAN ALUMNI (dengan token) — SUDAH MENDUKUNG PAGINATION
// ======================
pekerjaan := app.Group("/pekerjaan_alumni", middleware.JWTProtected(""))

// ✅ Route pagination (utama)
pekerjaan.Get("/", service.GetPekerjaanPaginationService)

// ✅ Route untuk action (softdelete, restore, harddelete, trash)
pekerjaan.All("/action/:id?", middleware.PekerjaanActionMiddleware, service.ActionPekerjaanService)

// ✅ Route lainnya
pekerjaan.Get("/alumni/:alumni_id", middleware.JWTProtected("admin"), service.GetPekerjaanByAlumniIDService)
pekerjaan.Post("/", middleware.JWTProtected("admin"), service.CreatePekerjaanService)
pekerjaan.Put("/:id", middleware.JWTProtected("admin"), service.UpdatePekerjaanService)
pekerjaan.Get("/:id", service.GetPekerjaanByIDService)

// untuk detail routenya

// Trash (User/Admin) = jadi jika user dia hnaya bisa liat punya dia sendiri dan p[unay user lain tidka muncul
// GET /pekerjaan_alumni/action?action=trash

// Soft Delete (User/Admin) = sesuaikan dengan id user 77=bisa ganti
// PUT/pekerjaan_alumni/action/77?action=softdelete

// Restore (User/Admin) = sesuaikan dengan id user 77=bisa ganti
// PUT/pekerjaan_alumni/action/77?action=restore

// harddelete(User/Admin) = sesuaikan dengan id user 77=bisa ganti
// PUT/pekerjaan_alumni/action/77?action=harddelete

	// ======================
// 🔷 ROUTE MONGO DB — PEKERJAAN ALUMNI
// ======================
mongo := app.Group("/mongo/pekerjaan", middleware.JWTProtected(""))

// ✅ GET all (Admin/User)
mongo.Get("/", service.GetAllPekerjaanMongoService)

// ✅ GET by ID
mongo.Get("/:id", service.GetPekerjaanByIDMongoService)

// ✅ GET by Alumni ID (Admin only)
mongo.Get("/alumni/:alumni_id", middleware.JWTProtected("admin"), service.GetPekerjaanByAlumniIDMongoService)

// ✅ POST (Admin only)
mongo.Post("/", middleware.JWTProtected("admin"), service.CreatePekerjaanMongoService)

// ✅ PUT (Admin only)
mongo.Put("/:id", middleware.JWTProtected("admin"), service.UpdatePekerjaanMongoService)

// ✅ DELETE (Admin only)
mongo.Delete("/:id", middleware.JWTProtected("admin"), service.DeletePekerjaanMongoService)
}