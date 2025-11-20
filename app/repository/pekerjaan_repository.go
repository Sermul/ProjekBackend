package repository

import (
"TUGAS_CRUD/app/model"
"TUGAS_CRUD/database"
"fmt"
"log"
"database/sql"
	
)
// struct yang ditambah untuk menjalankan soft delete nya
type PekerjaanRepository struct {
	db *sql.DB
	
}


func GetAllPekerjaan() ([]model.PekerjaanAlumni, error) {
	rows, err := database.DB.Query(`SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
		lokasi_kerja, gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
		to_char(tanggal_selesai_kerja,'YYYY-MM-DD'), status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja,
			&p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func GetPekerjaanByID(id int) (model.PekerjaanAlumni, error) {
	var p model.PekerjaanAlumni
	err := database.DB.QueryRow(`SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
		gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
		to_char(tanggal_selesai_kerja,'YYYY-MM-DD'), status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni WHERE id=$1`, id).Scan(
		&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja,
		&p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
		&p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

func CreatePekerjaan(p *model.PekerjaanAlumni) error {
	return database.DB.QueryRow(`INSERT INTO pekerjaan_alumni 
	(alumni_id,nama_perusahaan,posisi_jabatan,bidang_industri,lokasi_kerja,
	gaji_range,tanggal_mulai_kerja,tanggal_selesai_kerja,status_pekerjaan,deskripsi_pekerjaan,created_at,updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7::date,NULLIF($8,'')::date,$9,$10,NOW(),NOW())
	RETURNING id, created_at, updated_at`,
		p.AlumniID,p.NamaPerusahaan,p.PosisiJabatan,p.BidangIndustri,p.LokasiKerja,
		p.GajiRange,p.TanggalMulai,p.TanggalSelesai,p.StatusPekerjaan,p.Deskripsi,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func UpdatePekerjaan(id int, p *model.PekerjaanAlumni) error {
	return database.DB.QueryRow(`UPDATE pekerjaan_alumni SET alumni_id=$1,nama_perusahaan=$2,posisi_jabatan=$3,
		bidang_industri=$4,lokasi_kerja=$5,gaji_range=$6,tanggal_mulai_kerja=$7::date,
		tanggal_selesai_kerja=NULLIF($8,'')::date,status_pekerjaan=$9,deskripsi_pekerjaan=$10,updated_at=NOW()
		WHERE id=$11 RETURNING created_at,updated_at`,
		p.AlumniID,p.NamaPerusahaan,p.PosisiJabatan,p.BidangIndustri,p.LokasiKerja,
		p.GajiRange,p.TanggalMulai,p.TanggalSelesai,p.StatusPekerjaan,p.Deskripsi,id,
	).Scan(&p.CreatedAt, &p.UpdatedAt)
}

func DeletePekerjaan(id int) error {
	_, err := database.DB.Exec("DELETE FROM pekerjaan_alumni WHERE id=$1", id)
	return err
}



func GetPekerjaanByAlumniID(alumniID int) ([]model.PekerjaanAlumni, error) {
	rows, err := database.DB.Query(`SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
		lokasi_kerja, gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
		to_char(tanggal_selesai_kerja,'YYYY-MM-DD'), status_pekerjaan, deskripsi_pekerjaan,
		created_at, updated_at
		FROM pekerjaan_alumni WHERE alumni_id=$1 ORDER BY id ASC`, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja,
			&p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan, &p.Deskripsi,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}



// unutk modul 6
func GetPekerjaanRepo(search, sortBy, order string, limit, offset int) ([]model.PekerjaanAlumni, error) {
    query := fmt.Sprintf(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
               lokasi_kerja, gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
               to_char(tanggal_selesai_kerja,'YYYY-MM-DD'), status_pekerjaan,
               deskripsi_pekerjaan, created_at, updated_at
        FROM pekerjaan_alumni
        WHERE nama_perusahaan ILIKE $1 OR posisi_jabatan ILIKE $1 OR lokasi_kerja ILIKE $1
        ORDER BY %s %s
        LIMIT $2 OFFSET $3
    `, sortBy, order)

    rows, err := database.DB.Query(query, "%"+search+"%", limit, offset)
    if err != nil {
        log.Println("Query error:", err)
        return nil, err
    }
    defer rows.Close()

    var list []model.PekerjaanAlumni
    for rows.Next() {
        var p model.PekerjaanAlumni
        if err := rows.Scan(
            &p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri,
            &p.LokasiKerja, &p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai,
            &p.StatusPekerjaan, &p.Deskripsi, &p.CreatedAt, &p.UpdatedAt,
        ); err != nil {
            return nil, err
        }
        list = append(list, p)
    }
    return list, nil
}

func CountPekerjaanRepo(search string) (int, error) {
    var total int
    query := `SELECT COUNT(*) FROM pekerjaan_alumni WHERE nama_perusahaan ILIKE $1 OR posisi_jabatan ILIKE $1 OR lokasi_kerja ILIKE $1`
    err := database.DB.QueryRow(query, "%"+search+"%").Scan(&total)
    if err != nil && err != sql.ErrNoRows {
        return 0, err
    }
    return total, nil
}



func SoftDeleteByUser(pekerjaanID int, alumniID int) error {
    _, err := database.DB.Exec(`
        UPDATE pekerjaan_alumni 
        SET deleteadd = NOW()
        WHERE id = $1 AND alumni_id = $2 AND deleteadd IS NULL
    `, pekerjaanID, alumniID)
    return err
}

// ✅ Admin bisa soft delete pekerjaan siapa saja
func SoftDeleteByAdmin(pekerjaanID int) error {
    _, err := database.DB.Exec(`
        UPDATE pekerjaan_alumni 
        SET deleteadd = NOW()
        WHERE id = $1 AND deleteadd IS NULL
    `, pekerjaanID)
    return err
}

func SoftDeleteAll() error {
    _, err := database.DB.Exec(`
        UPDATE pekerjaan_alumni 
        SET deleteadd = NOW()
        WHERE deleteadd IS NULL
    `)
    return err
}

func GetTrashPekerjaan() ([]model.PekerjaanAlumni, error) {
	rows, err := database.DB.Query(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
		       lokasi_kerja, gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
		       to_char(tanggal_selesai_kerja,'YYYY-MM-DD'),
		       status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at, deleteadd
		FROM pekerjaan_alumni
		WHERE deleteadd IS NOT NULL
		ORDER BY deleteadd DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri,
			&p.LokasiKerja, &p.GajiRange, &p.TanggalMulai, &p.TanggalSelesai,
			&p.StatusPekerjaan, &p.Deskripsi, &p.CreatedAt, &p.UpdatedAt, &p.DeleteAdd,
		); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}


//untuk Restore 
func RestorePekerjaanByID(id int) error {
	_, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni
		SET deleteadd = NULL, updated_at = NOW()
		WHERE id = $1 AND deleteadd IS NOT NULL`, id)
	return err
}
// Update data yang ada di trash
func UpdateTrashPekerjaan(id int, p *model.PekerjaanAlumni) error {
	return database.DB.QueryRow(`
		UPDATE pekerjaan_alumni 
		SET nama_perusahaan=$1, posisi_jabatan=$2, bidang_industri=$3,
		    lokasi_kerja=$4, gaji_range=$5, tanggal_mulai_kerja=$6::date,
		    tanggal_selesai_kerja=NULLIF($7,'')::date, status_pekerjaan=$8,
		    deskripsi_pekerjaan=$9, updated_at=NOW()
		WHERE id=$10 AND deleteadd IS NOT NULL
		RETURNING updated_at`,
		p.NamaPerusahaan, p.PosisiJabatan, p.BidangIndustri,
		p.LokasiKerja, p.GajiRange, p.TanggalMulai, p.TanggalSelesai,
		p.StatusPekerjaan, p.Deskripsi, id,
	).Scan(&p.UpdatedAt)
}

func HardDeletePekerjaanByID(id string) error {
	_, err := database.DB.Exec(`
		DELETE FROM pekerjaan_alumni
		WHERE id = $1
	`, id)
	return err
}

// ✅ Ambil pekerjaan milik user (untuk alumni login)
func GetPekerjaanByAlumniIDForUser(alumniID int) ([]model.PekerjaanAlumni, error) {
	rows, err := database.DB.Query(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
			   lokasi_kerja, gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
			   to_char(tanggal_selesai_kerja,'YYYY-MM-DD'), status_pekerjaan,
			   deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni
		WHERE alumni_id = $1 AND deleteadd IS NULL
		ORDER BY id ASC`, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan,
			&p.Deskripsi, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}
func GetTrashPekerjaanByAlumniID(alumniID int) ([]model.PekerjaanAlumni, error) {
	rows, err := database.DB.Query(`
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
               gaji_range, to_char(tanggal_mulai_kerja,'YYYY-MM-DD'),
               to_char(tanggal_selesai_kerja,'YYYY-MM-DD'),
               status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at, deleteadd
        FROM pekerjaan_alumni
        WHERE deleteadd IS NOT NULL AND alumni_id = $1
        ORDER BY deleteadd DESC
    `, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulai, &p.TanggalSelesai, &p.StatusPekerjaan,
			&p.Deskripsi, &p.CreatedAt, &p.UpdatedAt, &p.DeleteAdd,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, nil
}

func RestorePekerjaanByUser(id, alumniID int) error {
	result, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni
		SET deleteadd = NULL, updated_at = NOW()
		WHERE id = $1 AND alumni_id = $2 AND deleteadd IS NOT NULL
	`, id, alumniID)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		// tidak ada data yang diubah, berarti bukan milik user ini
		return fmt.Errorf("kamu tidak punya akses untuk restore data ini")
	}

	return nil
}


func HardDeletePekerjaanByUser(id string, alumniID int) error {
	_, err := database.DB.Exec(`
		DELETE FROM pekerjaan_alumni
		WHERE id = $1 AND alumni_id = $2
	`, id, alumniID)
	return err
}
