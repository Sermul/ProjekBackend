package model

import "time"

type PekerjaanAlumni struct {
	ID              int        `json:"id"`
	AlumniID        int        `json:"alumni_id"`
	NamaPerusahaan  string     `json:"nama_perusahaan"`
	PosisiJabatan   string     `json:"posisi_jabatan"`
	BidangIndustri  string     `json:"bidang_industri"`
	LokasiKerja     string     `json:"lokasi_kerja"`
	GajiRange       *string    `json:"gaji_range"`
	TanggalMulai    string     `json:"tanggal_mulai_kerja"`
	TanggalSelesai  *string    `json:"tanggal_selesai_kerja"`
	StatusPekerjaan string     `json:"status_pekerjaan"`
	Deskripsi       *string    `json:"deskripsi_pekerjaan"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeleteAdd		*time.Time	`json:"deleteadd"`
}
// Struct tambahan khusus tampilan ringkas di halaman Trash
type PekerjaanTrash struct {
	ID             int        `json:"id"`
	NamaPerusahaan string     `json:"nama_perusahaan"`
	PosisiJabatan  string     `json:"posisi_jabatan"`
	DeleteAdd		*time.Time	`json:"deleteadd"`
}