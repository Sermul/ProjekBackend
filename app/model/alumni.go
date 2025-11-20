package model

import "time"

type Alumni struct {
	ID         int        `json:"id"`
	UserID      int    `json:"user_id"`
	NIM        string     `json:"nim"`
	Nama       string     `json:"nama"`
	Jurusan    string     `json:"jurusan"`
	Angkatan   int        `json:"angkatan"`
	TahunLulus int        `json:"tahun_lulus"`
	Email      string     `json:"email"`
	NoHp       string     `json:"no_hp"`
	Alamat     string     `json:"alamat"`
	Pekerjaan  *string    `json:"pekerjaan"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	
}
type AlumniCount struct {
    Tahun  int `json:"tahun"`
    Jumlah int `json:"jumlah"`
}
