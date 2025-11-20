package repository

import (
	"fmt"
	"log"
	"database/sql"
	"TUGAS_CRUD/app/model"
	"TUGAS_CRUD/database"
)


// ✅ Ambil semua data alumni dari database
func GetAllAlumni() ([]model.Alumni, error) {
	// Kirim query ke database → ambil semua kolom dari tabel alumni
	rows, err := database.DB.Query(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus,
		       email, no_hp, alamat, pekerjaan_alumni, created_at, updated_at
		FROM alumni ORDER BY id ASC`)
	if err != nil {
		return nil, err // kalau query gagal → kirim error ke service
	}
	defer rows.Close()

	var list []model.Alumni
	for rows.Next() {
		var a model.Alumni
		// Scan = ambil setiap kolom dari hasil query dan masukkan ke struct a
		if err := rows.Scan(
			&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan,
			&a.TahunLulus, &a.Email, &a.NoHp, &a.Alamat, &a.Pekerjaan,
			&a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, a) // masukkan ke slice list
	}
	return list, nil // return slice berisi semua alumni
}


// ✅ Ambil 1 data alumni berdasarkan ID
func GetAlumniByID(id int) (model.Alumni, error) {
	var a model.Alumni
	// Query hanya satu baris (pakai QueryRow)
	err := database.DB.QueryRow(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus,
		       email, no_hp, alamat, pekerjaan_alumni, created_at, updated_at
		FROM alumni WHERE id=$1`, id).Scan(
		&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan,
		&a.TahunLulus, &a.Email, &a.NoHp, &a.Alamat, &a.Pekerjaan,
		&a.CreatedAt, &a.UpdatedAt,
	)
	return a, err
}


// ✅ Tambah data alumni baru
func CreateAlumni(a *model.Alumni) error {
	// INSERT data baru ke tabel alumni
	// RETURNING = langsung kembalikan id, created_at, updated_at setelah disimpan
	return database.DB.QueryRow(`
		INSERT INTO alumni 
		(nim,nama,jurusan,angkatan,tahun_lulus,email,no_hp,alamat,pekerjaan_alumni,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW(),NOW())
		RETURNING id, created_at, updated_at`,
		a.NIM, a.Nama, a.Jurusan, a.Angkatan, a.TahunLulus,
		a.Email, a.NoHp, a.Alamat, a.Pekerjaan,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	// hasilnya langsung diisi ke struct a, supaya bisa di-return ke service
}


// ✅ Update data alumni berdasarkan ID
func UpdateAlumni(id int, a *model.Alumni) error {
	// UPDATE data sesuai ID
	return database.DB.QueryRow(`
		UPDATE alumni 
		SET nim=$1,nama=$2,jurusan=$3,angkatan=$4,tahun_lulus=$5,
		    email=$6,no_hp=$7,alamat=$8,pekerjaan_alumni=$9,updated_at=NOW()
		WHERE id=$10
		RETURNING created_at,updated_at`,
		a.NIM,a.Nama,a.Jurusan,a.Angkatan,a.TahunLulus,
		a.Email,a.NoHp,a.Alamat,a.Pekerjaan,id,
	).Scan(&a.CreatedAt,&a.UpdatedAt)
}


// ✅ Hapus data alumni berdasarkan ID
func DeleteAlumni(id int) error {
	// Exec = jalankan query tanpa return data
	_, err := database.DB.Exec("DELETE FROM alumni WHERE id=$1", id)
	return err
}


// ✅ Hitung jumlah alumni berdasarkan tahun angkatan
func CountAlumniByTahun(tahun int) (int, error) {
	var count int
	// Query menghitung jumlah baris (COUNT) di tabel alumni sesuai angkatan
	err := database.DB.QueryRow(`
		SELECT COUNT(*) FROM alumni WHERE angkatan=$1`, tahun).Scan(&count)
	return count, err
}


// utambahn untuk modul 6
func GetAlumniRepo(search, sortBy, order string, limit, offset int) ([]model.Alumni, error) {
    query := fmt.Sprintf(`
        SELECT id, nama, email, created_at
        FROM alumni
        WHERE nama ILIKE $1 OR email ILIKE $1
        ORDER BY %s %s
        LIMIT $2 OFFSET $3
    `, sortBy, order)

    rows, err := database.DB.Query(query, "%"+search+"%", limit, offset)
    if err != nil {
        log.Println("Query error:", err)
        return nil, err
    }
    defer rows.Close()

    var alumni []model.Alumni
    for rows.Next() {
        var a model.Alumni
        if err := rows.Scan(&a.ID, &a.Nama, &a.Email, &a.CreatedAt); err != nil {
            return nil, err
        }
        alumni = append(alumni, a)
    }
    return alumni, nil
}

func CountAlumniRepo(search string) (int, error) {
    var total int
    query := `SELECT COUNT(*) FROM alumni WHERE nama ILIKE $1 OR email ILIKE $1`
    err := database.DB.QueryRow(query, "%"+search+"%").Scan(&total)
    if err != nil && err != sql.ErrNoRows {
        return 0, err
    }
    return total, nil
}