package model

import "go.mongodb.org/mongo-driver/bson/primitive"

// ✅ Struct versi MongoDB untuk koleksi "pekerjaan_alumni"
type PekerjaanMongo struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	AlumniID           int                `bson:"alumni_id" json:"alumni_id"`
	NamaPerusahaan     string             `bson:"nama_perusahaan" json:"nama_perusahaan"`
	PosisiJabatan      string             `bson:"posisi_jabatan" json:"posisi_jabatan"`
	BidangIndustri     string             `bson:"bidang_industri" json:"bidang_industri"`
	LokasiKerja        string             `bson:"lokasi_kerja" json:"lokasi_kerja"`
	GajiRange          *string            `bson:"gaji_range,omitempty" json:"gaji_range,omitempty"`
	TanggalMulaiKerja  string             `bson:"tanggal_mulai_kerja" json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja string            `bson:"tanggal_selesai_kerja,omitempty" json:"tanggal_selesai_kerja,omitempty"`
	StatusPekerjaan    string             `bson:"status_pekerjaan,omitempty" json:"status_pekerjaan,omitempty"`
	DeskripsiPekerjaan string             `bson:"deskripsi_pekerjaan,omitempty" json:"deskripsi_pekerjaan,omitempty"`
}
