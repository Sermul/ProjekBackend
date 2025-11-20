package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"strconv" // ✅ tambahkan ini

	"TUGAS_CRUD/app/model"        // ✅ tambahkan ini
	"TUGAS_CRUD/app/repository"   // ✅ tambahkan ini

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var collection *mongo.Collection // inisialisasi di main.go nanti

// ====================================
// 📤 Upload File
// ====================================
func UploadFileService(c *fiber.Ctx) error {
	role, _ := c.Locals("role").(string)

	alumniIDInterface := c.Locals("alumni_id")
	var alumniID string
	switch v := alumniIDInterface.(type) {
	case string:
		alumniID = v
	case int:
		alumniID = fmt.Sprintf("%d", v)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "alumni_id tidak valid"})
	}

	// Admin boleh upload untuk user lain
	if role == "admin" && c.Params("alumni_id") != "" {
		alumniID = c.Params("alumni_id")
	}

	// User TIDAK boleh upload untuk orang lain
	if role == "user" && c.Params("alumni_id") != "" {
		return c.Status(403).JSON(fiber.Map{"error": "User tidak diperbolehkan upload untuk user lain"})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "File tidak ditemukan"})
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))

	// Tentukan folder + batas ukuran berdasarkan tipe file
	var uploadFolder string
	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
		if file.Size > 1*1024*1024 {
			return c.Status(400).JSON(fiber.Map{"error": "Ukuran foto maksimal 1MB"})
		}
		uploadFolder = "./uploads/foto"
	} else if ext == ".pdf" {
		if file.Size > 2*1024*1024 {
			return c.Status(400).JSON(fiber.Map{"error": "Ukuran sertifikat maksimal 2MB"})
		}
		uploadFolder = "./uploads/sertifikat"
	} else {
		return c.Status(400).JSON(fiber.Map{"error": "Format file tidak didukung (hanya JPG, PNG, atau PDF)"})
	}

	// Buat folder jika belum ada
	os.MkdirAll(uploadFolder, os.ModePerm)

	// Nama file unik
	newFileName := fmt.Sprintf("%s_%d%s", alumniID, time.Now().Unix(), ext)
	savePath := filepath.Join(uploadFolder, newFileName)

	// Simpan file ke folder
	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan file"})
	}

	// Simpan metadata ke MongoDB sesuai model
	record := model.UploadFile{
		FileName:     newFileName,
		OriginalName: file.Filename,
		FilePath:     savePath,
		FileSize:     file.Size,
		FileType:     ext,
		UploadedAt:   time.Now(),
		UploadedBy:   atoi(alumniID),
	}

	err = repository.CreateUpload(&record)
	if err != nil {
		os.Remove(savePath)
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan metadata ke database"})
	}

	return c.JSON(fiber.Map{
		"message": "Upload berhasil ✅",
		"file":    record,
	})
}

// helper convert string to int
func atoi(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}


// ====================================
// 📂 Ambil Semua File
// ====================================
func GetAllFilesService(c *fiber.Ctx) error {
	role, _ := c.Locals("role").(string)
	alumniIDInterface := c.Locals("alumni_id")

	var alumniID string
	switch v := alumniIDInterface.(type) {
	case string:
		alumniID = v
	case int:
		alumniID = fmt.Sprintf("%d", v)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "alumni_id tidak valid atau tidak ditemukan",
		})
	}

	filter := bson.M{}

	if role == "user" {
		filter = bson.M{"alumni_id": alumniID}
	}

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data"})
	}
	defer cursor.Close(context.TODO())

	var files []bson.M
	if err := cursor.All(context.TODO(), &files); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal membaca data"})
	}

	if role == "user" && len(files) == 0 {
		return c.JSON(fiber.Map{
			"message": "Tidak ada file yang diupload oleh user ini",
			"files":   []bson.M{},
		})
	}

	return c.JSON(files)
}

// ====================================
// ❌ Hapus File
// ====================================
func DeleteFileService(c *fiber.Ctx) error {
	role, _ := c.Locals("role").(string)
	alumniIDInterface := c.Locals("alumni_id")

	var alumniID string
	switch v := alumniIDInterface.(type) {
	case string:
		alumniID = v
	case int:
		alumniID = fmt.Sprintf("%d", v)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "alumni_id tidak valid atau tidak ditemukan",
		})
	}

	idParam := c.Params("id")
	fileID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID file tidak valid"})
	}

	var fileData bson.M
	err = collection.FindOne(context.TODO(), bson.M{"_id": fileID}).Decode(&fileData)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "File tidak ditemukan"})
	}

	if role == "user" && fileData["alumni_id"] != alumniID {
		return c.Status(403).JSON(fiber.Map{"error": "Kamu tidak punya izin untuk menghapus file ini"})
	}

	_, err = collection.DeleteOne(context.TODO(), bson.M{"_id": fileID})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus dari database"})
	}

	path := fileData["path"].(string)
	_ = os.Remove(path) // tidak fatal kalau gagal hapus file fisik

	return c.JSON(fiber.Map{
		"message": "File berhasil dihapus",
		"id":      idParam,
	})
}

// ====================================
// ⚙️ Inisialisasi Koleksi MongoDB
// ====================================
func InitFileCollection(db *mongo.Database) {
	collection = db.Collection("uploads")
	fmt.Println("✅ Koleksi 'uploads' siap digunakan")
}




func GetFileByIDService(c *fiber.Ctx) error {
	role, _ := c.Locals("role").(string)
	alumniIDInterface := c.Locals("alumni_id")

	var alumniID string
	switch v := alumniIDInterface.(type) {
	case string:
		alumniID = v
	case int:
		alumniID = fmt.Sprintf("%d", v)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "alumni_id tidak valid atau tidak ditemukan",
		})
	}

	idParam := c.Params("id")

	// Konversi ID string ke ObjectID MongoDB
	fileID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID file tidak valid"})
	}

	// Cari data file di MongoDB
	var fileData bson.M
	err = collection.FindOne(context.TODO(), bson.M{"_id": fileID}).Decode(&fileData)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "File tidak ditemukan"})
	}

	// 🔒 Cegah user biasa melihat file milik orang lain
	if role == "user" && fileData["alumni_id"] != alumniID {
		return c.Status(403).JSON(fiber.Map{"error": "Kamu tidak punya izin untuk melihat file ini"})
	}

	// ✅ Kalau admin atau pemilik file → boleh lihat
	return c.JSON(fileData)
}
