package service

import (
	
	"TUGAS_CRUD/app/model"
	"TUGAS_CRUD/app/repository"
	"github.com/gofiber/fiber/v2"
	"strconv"
)

// GetAlumniService godoc
// @Summary Menampilkan semua data alumni
// @Description Mengambil semua data alumni dari database
// @Tags Alumni
// @Accept json
// @Produce json
// @Success 200 {array} model.Alumni
// @Failure 500 {object} model.ErrorResponse
// @Router /alumni [get]
// ✅ Service untuk mengambil semua data alumni
func GetAlumniService(c *fiber.Ctx) error {
	// Ambil data alumni dari repository (DB)
	data, err := repository.GetAllAlumni()
	if err != nil {
		// Kalau ada error query → kirim status 500
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	// Kirim data alumni sebagai JSON
	return c.JSON(data)
}

// GetAlumniByIDService godoc
// @Summary Menampilkan data alumni berdasarkan ID
// @Description Mengambil data alumni spesifik dari database
// @Tags Alumni
// @Accept json
// @Produce json
// @Param id path int true "ID Alumni"
// @Success 200 {object} model.Alumni
// @Failure 404 {object} model.ErrorResponse
// @Router /alumni/{id} [get]
// ✅ Service untuk mengambil 1 alumni berdasarkan ID
func GetAlumniByIDService(c *fiber.Ctx) error {
	// Ambil ID dari parameter URL → ubah ke integer
	id, _ := strconv.Atoi(c.Params("id"))

	// Ambil data dari repository
	data, err := repository.GetAlumniByID(id)
	if err != nil {
		// Kalau tidak ketemu → kirim status 404
		return c.Status(404).JSON(fiber.Map{"error": "Alumni tidak ditemukan"})
	}
	return c.JSON(data)
}

// CreateAlumniService godoc
// @Summary Membuat data alumni baru
// @Description Menambahkan data alumni baru ke database
// @Tags Alumni
// @Accept json
// @Produce json
// @Param alumni body model.Alumni true "Data Alumni"
// @Success 201 {object} model.Alumni
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /alumni [post]
// ✅ Service untuk membuat alumni baru
func CreateAlumniService(c *fiber.Ctx) error {
	var req model.Alumni
	// Parse body JSON → masuk ke struct model.Alumni
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Simpan ke database lewat repository
	if err := repository.CreateAlumni(&req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Return data alumni yang baru dibuat + status 201
	return c.Status(201).JSON(req)
}

// UpdateAlumniService godoc
// @Summary Memperbarui data alumni
// @Description Mengupdate data alumni berdasarkan ID
// @Tags Alumni
// @Accept json
// @Produce json
// @Param id path int true "ID Alumni"
// @Param alumni body model.Alumni true "Data Alumni"
// @Success 200 {object} model.Alumni
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /alumni/{id} [put]
// ✅ Service untuk update data alumni
func UpdateAlumniService(c *fiber.Ctx) error {
	// Ambil ID dari parameter URL
	id, _ := strconv.Atoi(c.Params("id"))

	var req model.Alumni
	// Parse body JSON → masuk ke struct
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	// Update data di DB lewat repository
	if err := repository.UpdateAlumni(id, &req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Kirim data yang sudah diupdate
	return c.JSON(req)
}

// DeleteAlumniService godoc
// @Summary Menghapus data alumni
// @Description Menghapus data alumni berdasarkan ID (hanya pemilik dapat menghapus datanya)
// @Tags Alumni
// @Accept json
// @Produce json
// @Param id path int true "ID Alumni"
// @Success 200 {object} model.Alumni
// @Failure 403 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /alumni/{id} [delete]
func DeleteAlumniService(c *fiber.Ctx) error {
    // Ambil ID dari parameter URL
    id, _ := strconv.Atoi(c.Params("id"))

    // Ambil user yang sedang login dari token (middleware JWT)
    user := c.Locals("user")
    userData := user.(model.User)
    userIDFromToken := userData.ID

    // Ambil data alumni dari DB berdasarkan ID
    alumni, err := repository.GetAlumniByID(id)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "Alumni tidak ditemukan"})
    }

    // Cek apakah user yang login adalah pemilik data
    if userIDFromToken != alumni.UserID {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "You can only delete your own data",
        })
    }

    // Kalau lolos validasi → hapus data
    if err := repository.DeleteAlumni(id); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{"message": "Alumni berhasil dihapus"})
}


// CountAlumniByTahunService godoc
// @Summary Menghitung jumlah alumni per tahun
// @Description Menghitung jumlah alumni berdasarkan angkatan/tahun tertentu
// @Tags Alumni
// @Accept json
// @Produce json
// @Param tahun path int true "Tahun Angkatan"
// @Success 200 {object} model.AlumniCount
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /alumni/count/{tahun} [get]
// ✅ Service untuk menghitung jumlah alumni per tahun
func CountAlumniByTahunService(c *fiber.Ctx) error {
	// Ambil tahun dari parameter URL → pastikan integer
	tahun, err := strconv.Atoi(c.Params("tahun"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Tahun tidak valid"})
	}

	// Panggil repository untuk hitung jumlah alumni dengan angkatan = tahun
	count, err := repository.CountAlumniByTahun(tahun)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Gunakan struct khusus untuk response supaya rapi
	result := model.AlumniCount{
		Tahun:  tahun,
		Jumlah: count,
	}

	// Return hasilnya
	return c.JSON(result)
}


// GetAlumniPaginationService godoc
// @Summary Menampilkan data alumni dengan pagination, sorting, dan search
// @Description Mengambil data alumni berdasarkan query ?page=&limit=&sortBy=&order=&search=
// @Tags Alumni
// @Accept json
// @Produce json
// @Param page query int false "Halaman"
// @Param limit query int false "Jumlah data per halaman"
// @Param sortBy query string false "Kolom untuk sorting"
// @Param order query string false "Urutan (asc/desc)"
// @Param search query string false "Kata kunci pencarian"
// @Success 200 {object} model.AlumniResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /alumni/pagination [get]
// untuk modul 6
// ✅ Service untuk ambil alumni dengan pagination, sorting, search
func GetAlumniPaginationService(c *fiber.Ctx) error {
	// Ambil parameter dari query ?page=&limit=&sortBy=&order=&search=
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	sortBy := c.Query("sortBy", "id")
	order := c.Query("order", "asc")
	search := c.Query("search", "")

	offset := (page - 1) * limit

	// Validasi sortBy supaya aman dari SQL Injection
	sortByWhitelist := map[string]bool{
		"id": true, "nama": true, "email": true, "created_at": true,
	}
	if !sortByWhitelist[sortBy] {
		sortBy = "id"
	}

	// Validasi order
	if order != "desc" {
		order = "asc"
	}

	// Ambil data alumni dari repository
	alumni, err := repository.GetAlumniRepo(search, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data alumni"})
	}

	// Hitung total data untuk pagination
	total, err := repository.CountAlumniRepo(search)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghitung total alumni"})
	}

	// Bungkus ke response
	response := model.AlumniResponse{
		Data: alumni,
		Meta: model.MetaInfo{
			Page:   page,
			Limit:  limit,
			Total:  total,
			Pages:  (total + limit - 1) / limit,
			SortBy: sortBy,
			Order:  order,
			Search: search,
		},
	}

	return c.JSON(response)
}
