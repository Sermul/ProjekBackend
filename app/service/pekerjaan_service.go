package service

import (
	"TUGAS_CRUD/app/model"
	"TUGAS_CRUD/app/repository"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	// "CRUD_APP/database"
)

// ✅ Ambil semua data pekerjaan alumni
func GetPekerjaanService(c *fiber.Ctx) error {
	// Panggil repository untuk ambil semua pekerjaan
	data, err := repository.GetAllPekerjaan()
	if err != nil {
		// Kalau query error → kirim status 500
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(data)
}

// ✅ Ambil data pekerjaan berdasarkan ID pekerjaan
func GetPekerjaanByIDService(c *fiber.Ctx) error {
	// Ambil ID dari URL → konversi ke integer
	id, _ := strconv.Atoi(c.Params("id"))

	data, err := repository.GetPekerjaanByID(id)
	if err != nil {
		// Kalau tidak ketemu → kirim 404
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
	}
	return c.JSON(data)
}

// ✅ Tambah pekerjaan baru
func CreatePekerjaanService(c *fiber.Ctx) error {
	var req model.PekerjaanAlumni

	// Parse body JSON ke struct model.PekerjaanAlumni
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Simpan ke database
	if err := repository.CreatePekerjaan(&req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Return data yang baru disimpan
	return c.Status(201).JSON(req)
}

// ✅ Update pekerjaan berdasarkan ID
func UpdatePekerjaanService(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var req model.PekerjaanAlumni

	// Parse body JSON ke struct
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Update data di DB
	if err := repository.UpdatePekerjaan(id, &req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(req)
}

// ✅ Hapus pekerjaan berdasarkan ID
func DeletePekerjaanService(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	// Hapus dari DB
	if err := repository.DeletePekerjaan(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil dihapus"})
}

// ✅ Ambil pekerjaan berdasarkan alumni_id
func GetPekerjaanByAlumniIDService(c *fiber.Ctx) error {
	// Ambil alumni_id dari URL
	alumniID, err := strconv.Atoi(c.Params("alumni_id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Alumni ID tidak valid"})
	}

	// Ambil data pekerjaan sesuai alumni_id
	data, err := repository.GetPekerjaanByAlumniID(alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Kalau tidak ada data → return 404
	if len(data) == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan alumni tidak ditemukan"})
	}

	return c.JSON(data)
}

// untuk modul6
func GetPekerjaanPaginationService(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	sortBy := c.Query("sortBy", "id")
	order := c.Query("order", "asc")
	search := c.Query("search", "")

	offset := (page - 1) * limit

	// whitelist kolom
	sortByWhitelist := map[string]bool{
		"id": true, "nama_perusahaan": true, "posisi_jabatan": true,
		"lokasi_kerja": true, "created_at": true,
	}
	if !sortByWhitelist[sortBy] {
		sortBy = "id"
	}
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	data, err := repository.GetPekerjaanRepo(search, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data pekerjaan"})
	}

	total, err := repository.CountPekerjaanRepo(search)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghitung total pekerjaan"})
	}

	return c.JSON(model.PekerjaanResponse{
		Data: data,
		Meta: model.MetaInfo{
			Page:   page,
			Limit:  limit,
			Total:  total,
			Pages:  (total + limit - 1) / limit,
			SortBy: sortBy,
			Order:  order,
			Search: search,
		},
	})
}

// ✅ User hanya bisa soft delete pekerjaannya sendiri
func SoftDeletePekerjaanByUser(c *fiber.Ctx) error {
	pekerjaanID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID pekerjaan tidak valid"})
	}

	alumniIDPtr := c.Locals("alumni_id").(*int)
	if alumniIDPtr == nil {
		return c.Status(400).JSON(fiber.Map{"error": "alumni_id tidak ditemukan di token"})
	}
	alumniID := *alumniIDPtr

	// 🔍 Cek dulu apakah pekerjaan ini benar milik user yang login
	data, err := repository.GetPekerjaanByID(pekerjaanID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
	}

	if data.AlumniID != alumniID {
		return c.Status(403).JSON(fiber.Map{"error": "Kamu tidak punya akses untuk menghapus pekerjaan ini"})
	}

	// Kalau milik sendiri → boleh soft delete
	if err := repository.SoftDeleteByUser(pekerjaanID, alumniID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan kamu berhasil di-soft delete"})
}

// ✅ Admin bisa soft delete pekerjaan siapa saja
func SoftDeletePekerjaanByAdmin(c *fiber.Ctx) error {
	pekerjaanID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID pekerjaan tidak valid"})
	}

	// Tambahkan log biar kita tahu fungsinya terpanggil
	println("🔥 Admin mencoba soft delete untuk pekerjaan ID:", pekerjaanID)

	if err := repository.SoftDeleteByAdmin(pekerjaanID); err != nil {
		println("❌ Gagal soft delete:", err.Error())
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	println("Soft delete berhasil untuk ID:", pekerjaanID)
	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil di-soft delete oleh admin"})
}

// ✅ Admin bisa soft delete semua pekerjaan
func SoftDeleteAllPekerjaan(c *fiber.Ctx) error {
	if err := repository.SoftDeleteAll(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Semua pekerjaan berhasil di-soft delete"})
}

// UTS
func GetTrashPekerjaanService(c *fiber.Ctx) error {
	data, err := repository.GetTrashPekerjaan()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data trash"})
	}

	// ✅ Jangan return 404, tetap return array kosong agar frontend tidak error
	return c.JSON(fiber.Map{
		"message": "Data pekerjaan yang sudah dihapus (trash)",
		"data":    data,
	})
}


// Restore data dari soft delete (kembalikan deleteadd = NULL)
func RestorePekerjaanService(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID pekerjaan tidak valid"})
	}

	if err := repository.RestorePekerjaanByID(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengembalikan data pekerjaan"})
	}

	return c.JSON(fiber.Map{"message": " Data pekerjaan berhasil direstore"})
}

// Update data yang sudah ada di Trash
func UpdateTrashPekerjaanService(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var req model.PekerjaanAlumni

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	if err := repository.UpdateTrashPekerjaan(id, &req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengupdate data di trash"})
	}

	return c.JSON(fiber.Map{
		"message": " Data di trash berhasil diperbarui",
		"data":    req,
	})
}

func HardDeletePekerjaanByAdmin(c *fiber.Ctx) error {
	id := c.Params("id")

	err := repository.HardDeletePekerjaanByID(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Gagal menghapus data pekerjaan",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Pekerjaan berhasil dihapus permanen",
	})
}

// ✅ Ambil trash milik user login
func GetTrashPekerjaanByUserService(c *fiber.Ctx) error {
	alumniIDPtr := c.Locals("alumni_id").(*int)
	if alumniIDPtr == nil {
		return c.Status(400).JSON(fiber.Map{"error": "alumni_id tidak ditemukan di token"})
	}
	alumniID := *alumniIDPtr

	data, err := repository.GetTrashPekerjaanByAlumniID(alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil trash user"})
	}

	if len(data) == 0 {
		return c.Status(404).JSON(fiber.Map{"message": "Tidak ada data di trash Anda"})
	}

	return c.JSON(fiber.Map{
		"message": "Data pekerjaan Anda yang dihapus",
		"data":    data,
	})
}

// ✅ Restore pekerjaan milik sendiri
func RestorePekerjaanByUserService(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	alumniIDPtr := c.Locals("alumni_id").(*int)
	if alumniIDPtr == nil {
		return c.Status(400).JSON(fiber.Map{"error": "alumni_id tidak ditemukan di token"})
	}
	alumniID := *alumniIDPtr

	err := repository.RestorePekerjaanByUser(id, alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal merestore pekerjaan"})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil direstore"})
}

// ✅ Hard delete pekerjaan milik sendiri
func HardDeletePekerjaanByUserService(c *fiber.Ctx) error {
	id := c.Params("id")
	alumniIDPtr := c.Locals("alumni_id").(*int)
	if alumniIDPtr == nil {
		return c.Status(400).JSON(fiber.Map{"error": "alumni_id tidak ditemukan di token"})
	}
	alumniID := *alumniIDPtr

	err := repository.HardDeletePekerjaanByUser(id, alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus permanen pekerjaan"})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan Anda berhasil dihapus permanen"})
}

// ✅ Satu service utama untuk semua action (softdelete, restore, harddelete, trash)
func ActionPekerjaanService(c *fiber.Ctx) error {
	action := c.Query("action") // Ambil dari URL ?action=...
	role := c.Locals("role").(string)

	switch action {
	case "softdelete":
		if role == "admin" {
			return SoftDeletePekerjaanByAdmin(c)
		}
		return SoftDeletePekerjaanByUser(c)

	case "restore":
		if role == "admin" {
			return RestorePekerjaanService(c)
		}
		return RestorePekerjaanByUserService(c)

	case "harddelete":
		if role == "admin" {
			return HardDeletePekerjaanByAdmin(c)
		}
		return HardDeletePekerjaanByUserService(c)

	case "trash":
		if role == "admin" {
			return GetTrashPekerjaanService(c)
		}
		return GetTrashPekerjaanByUserService(c)

	default:
		return c.Status(400).JSON(fiber.Map{"error": "Action tidak dikenali"})
	}
}
