package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"TUGAS_CRUD/app/model"
	"TUGAS_CRUD/database"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var pekerjaanCollection *mongo.Collection

// ✅ Inisialisasi koleksi MongoDB
func InitPekerjaanCollection() {
	pekerjaanCollection = database.Mongo.Collection("pekerjaan_alumni")
}

// ✅ Ambil semua data
func GetAllPekerjaanMongo() ([]model.PekerjaanMongo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := pekerjaanCollection.Find(ctx, bson.M{}, options.Find().SetLimit(50))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.PekerjaanMongo
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

// ✅ Migrasi dari PostgreSQL ke MongoDB
func MigratePekerjaanFromPostgres() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dataPostgres, err := GetAllPekerjaan()
	if err != nil {
		return err
	}

	var docs []interface{}
	for _, p := range dataPostgres {
		docs = append(docs, bson.M{
			"alumni_id":             p.AlumniID,
			"nama_perusahaan":       p.NamaPerusahaan,
			"posisi_jabatan":        p.PosisiJabatan,
			"bidang_industri":       p.BidangIndustri,
			"lokasi_kerja":          p.LokasiKerja,
			"gaji_range":            p.GajiRange,
			"tanggal_mulai_kerja":   p.TanggalMulai,
			"tanggal_selesai_kerja": p.TanggalSelesai,
			"status_pekerjaan":      p.StatusPekerjaan,
			"deskripsi_pekerjaan":   p.Deskripsi,
		})
	}

	if len(docs) > 0 {
		_, err := pekerjaanCollection.InsertMany(ctx, docs)
		if err != nil {
			return err
		}
	}

	fmt.Println("✅ Migrasi data pekerjaan dari PostgreSQL ke MongoDB berhasil")
	return nil
}

// ✅ Tambah data baru
func CreatePekerjaanMongo(data *model.PekerjaanMongo) error {
	_, err := pekerjaanCollection.InsertOne(context.TODO(), data)
	if err != nil {
		return err
	}
	fmt.Println("✅ Data baru berhasil ditambahkan ke MongoDB")
	return nil
}

// ✅ Ambil data berdasarkan ID
func GetPekerjaanByIDMongo(id string) (*model.PekerjaanMongo, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var result model.PekerjaanMongo
	err = pekerjaanCollection.FindOne(context.TODO(), bson.M{"_id": objID}).Decode(&result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// ✅ Update data berdasarkan ID

func UpdatePekerjaanMongo(id primitive.ObjectID, data *model.PekerjaanMongo) error {
	if pekerjaanCollection == nil {
		return fmt.Errorf("koleksi MongoDB belum diinisialisasi")
	}

	// Ambil data lama dulu
	var oldData model.PekerjaanMongo
	err := pekerjaanCollection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&oldData)
	if err != nil {
		return fmt.Errorf("data tidak ditemukan: %v", err)
	}

	updateFields := bson.M{}

	if data.NamaPerusahaan != "" {
		updateFields["nama_perusahaan"] = data.NamaPerusahaan
	} else {
		updateFields["nama_perusahaan"] = oldData.NamaPerusahaan
	}

	if data.PosisiJabatan != "" {
		updateFields["posisi_jabatan"] = data.PosisiJabatan
	} else {
		updateFields["posisi_jabatan"] = oldData.PosisiJabatan
	}

	if data.LokasiKerja != "" {
		updateFields["lokasi_kerja"] = data.LokasiKerja
	} else {
		updateFields["lokasi_kerja"] = oldData.LokasiKerja
	}

	if data.GajiRange != nil {
		updateFields["gaji_range"] = data.GajiRange
	} else {
		updateFields["gaji_range"] = oldData.GajiRange
	}

	if data.DeskripsiPekerjaan != "" {
		updateFields["deskripsi_pekerjaan"] = data.DeskripsiPekerjaan
	} else {
		updateFields["deskripsi_pekerjaan"] = oldData.DeskripsiPekerjaan
	}

	if data.StatusPekerjaan != "" {
		updateFields["status_pekerjaan"] = data.StatusPekerjaan
	} else {
		updateFields["status_pekerjaan"] = oldData.StatusPekerjaan
	}

	if data.TanggalMulaiKerja != "" {
		updateFields["tanggal_mulai_kerja"] = data.TanggalMulaiKerja
	} else {
		updateFields["tanggal_mulai_kerja"] = oldData.TanggalMulaiKerja
	}

	if data.TanggalSelesaiKerja != "" {
		updateFields["tanggal_selesai_kerja"] = data.TanggalSelesaiKerja
	} else {
		updateFields["tanggal_selesai_kerja"] = oldData.TanggalSelesaiKerja
	}

	filter := bson.M{"_id": id}
	update := bson.M{"$set": updateFields}

	result, err := pekerjaanCollection.UpdateOne(context.Background(), filter, update)
	if err != nil {
		return fmt.Errorf("gagal mengupdate data: %v", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("data dengan ID %s tidak ditemukan", id.Hex())
	}

	fmt.Println("✅ Data MongoDB berhasil diupdate:", id.Hex())
	return nil
}



// func UpdatePekerjaanMongo(id string, data *model.PekerjaanMongo) error {
// 	objID, err := primitive.ObjectIDFromHex(id)
// 	if err != nil {
// 		return fmt.Errorf("ID MongoDB tidak valid: %v", err)
// 	}

// 	updateData, err := bson.Marshal(data)
// 	if err != nil {
// 		return fmt.Errorf("gagal mengonversi data ke BSON: %v", err)
// 	}

// 	var updateBson bson.M
// 	if err := bson.Unmarshal(updateData, &updateBson); err != nil {
// 		return fmt.Errorf("gagal unmarshal BSON: %v", err)
// 	}

// 	filter := bson.M{"_id": objID}
// 	update := bson.M{"$set": updateBson}

// 	result, err := pekerjaanCollection.UpdateOne(context.Background(), filter, update)
// 	if err != nil {
// 		return fmt.Errorf("gagal mengupdate data: %v", err)
// 	}

// 	if result.MatchedCount == 0 {
// 		return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
// 	}

// 	fmt.Println("✅ Data MongoDB berhasil diupdate:", id)
// 	return nil
// }

// ✅ Hapus data berdasarkan ID
func DeletePekerjaanMongo(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("ID MongoDB tidak valid: %w", err)
	}

	result, err := pekerjaanCollection.DeleteOne(context.TODO(), bson.M{"_id": objID})
	if err != nil {
		return fmt.Errorf("gagal menghapus data dari MongoDB: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}

	fmt.Println("🗑️ Data berhasil dihapus dari MongoDB")
	return nil
}

// ✅ Ambil data berdasarkan alumni_id
func GetPekerjaanByAlumniIDMongo(alumniIDStr string) ([]model.PekerjaanMongo, error) {
	alumniID, err := strconv.Atoi(alumniIDStr)
	if err != nil {
		return nil, fmt.Errorf("alumni_id tidak valid: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := pekerjaanCollection.Find(ctx, bson.M{"alumni_id": alumniID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []model.PekerjaanMongo
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}
