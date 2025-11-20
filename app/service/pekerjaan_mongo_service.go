package service

import (
	"TUGAS_CRUD/app/model"
	"TUGAS_CRUD/app/repository"
	"github.com/gofiber/fiber/v2"
	"fmt"
"go.mongodb.org/mongo-driver/bson/primitive"
)

// ✅ Ambil semua data (GET /mongo/pekerjaan)
func GetAllPekerjaanMongoService(c *fiber.Ctx) error {
	role := c.Locals("role").(string)

	// 🔧 Ambil alumni_id dan pastikan jadi string meskipun dari int
	alumniIDValue := c.Locals("alumni_id")
	var alumniID string

	switch v := alumniIDValue.(type) {
	case string:
		alumniID = v
	case int:
		alumniID = fmt.Sprintf("%d", v)
	case *int:
		alumniID = fmt.Sprintf("%d", *v)
	default:
		alumniID = fmt.Sprintf("%v", v)
	}

	var data []model.PekerjaanMongo
	var err error

	if role == "admin" {
		data, err = repository.GetAllPekerjaanMongo()
	} else {
		data, err = repository.GetPekerjaanByAlumniIDMongo(alumniID)
	}

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}

	return c.JSON(data)
}

// ✅ Ambil berdasarkan ID (GET /mongo/pekerjaan/:id)
func GetPekerjaanByIDMongoService(c *fiber.Ctx) error {
	id := c.Params("id")

	data, err := repository.GetPekerjaanByIDMongo(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Data tidak ditemukan"})
	}

	// Ambil role dan alumni_id dari token
	role := c.Locals("role").(string)
	alumniID := c.Locals("alumni_id")

	// ✅ Kalau user biasa, hanya boleh lihat data miliknya sendiri
	if role == "user" {
		// pastikan alumni_id tidak null dan cocok
		if data.AlumniID != alumniID {
			return c.Status(403).JSON(fiber.Map{
				"error": "Tidak boleh melihat data pekerjaan milik user lain",
			})
		}
	}

	return c.JSON(data)
}


// ✅ Ambil berdasarkan Alumni ID (GET /mongo/pekerjaan/alumni/:alumni_id)
func GetPekerjaanByAlumniIDMongoService(c *fiber.Ctx) error {
	alumniID := c.Params("alumni_id")

	data, err := repository.GetPekerjaanByAlumniIDMongo(alumniID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Data tidak ditemukan"})
	}
	return c.JSON(data)
}

// ✅ Tambah data baru (POST /mongo/pekerjaan)
func CreatePekerjaanMongoService(c *fiber.Ctx) error {
	var pekerjaan model.PekerjaanMongo

	if err := c.BodyParser(&pekerjaan); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	if err := repository.CreatePekerjaanMongo(&pekerjaan); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "Data berhasil ditambahkan",
		"data":    pekerjaan,
	})
}

// ✅ Update data (PUT /mongo/pekerjaan/:id)
func UpdatePekerjaanMongoService(c *fiber.Ctx) error {
	idParam := c.Params("id")

	// 🔄 Ubah ID dari string ke ObjectID
	objectID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "ID MongoDB tidak valid",
		})
	}

	var pekerjaan model.PekerjaanMongo
	if err := c.BodyParser(&pekerjaan); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	// 🔧 Kirim ObjectID ke repository
	if err := repository.UpdatePekerjaanMongo(objectID, &pekerjaan); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "Data berhasil diperbarui di MongoDB",
	})
}
// func UpdatePekerjaanMongoService(c *fiber.Ctx) error {
// 	id := c.Params("id")

// 	var pekerjaan model.PekerjaanMongo
// 	if err := c.BodyParser(&pekerjaan); err != nil {
// 		return c.Status(400).JSON(fiber.Map{"error": "Format JSON tidak valid"})
// 	}

// 	if err := repository.UpdatePekerjaanMongo(id, &pekerjaan); err != nil {
// 		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
// 	}

// 	return c.JSON(fiber.Map{"message": "Data berhasil diperbarui di MongoDB"})
// }

// ✅ Hapus data (DELETE /mongo/pekerjaan/:id)
func DeletePekerjaanMongoService(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := repository.DeletePekerjaanMongo(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Data berhasil dihapus dari MongoDB"})
}
