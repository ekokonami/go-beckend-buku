package models

import (
	"go-backend-buku/config"
	"database/sql" 
)

// Genre struct
type Buku struct {
	IdBuku   uint   `json:"id_buku"`   
	JudulBuku string `json:"judul_buku"` 
	Penulis string `json:"penulis"`
	IdGenre uint `json:"-"`
	Gambar string `json:"gambar_buku"`
	NamaGenre string `json:"nama_genre"`
}

//  menampilkan semua data buku 
func GetAllBuku() ([]Buku, error) {
	query := `
		SELECT 
			b.id_buku,
			b.judul_buku,
			b.penulis,
			b.id_genre,
			b.gambar_buku,
			g.nama_genre
		FROM buku b
		LEFT JOIN genre g ON b.id_genre = g.id_genre
		ORDER BY b.id_buku DESC
	`
	rows, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bukus []Buku
	for rows.Next() {
		var b Buku
		err := rows.Scan(&b.IdBuku, &b.JudulBuku, &b.Penulis, &b.IdGenre, &b.Gambar, &b.NamaGenre)
		if err != nil {
			return nil, err
		}
		bukus = append(bukus, b)
	}
	return bukus, nil
}

// ambil buku berdasarkan ID
func GetByIDBuku(id uint) (*Buku, error) {
	query := `
		SELECT 
			b.id_buku,
			b.judul_buku,
			b.penulis,
			b.id_genre,
			b.gambar_buku,
			g.nama_genre
		FROM buku b
		LEFT JOIN genre g ON b.id_genre = g.id_genre
		WHERE b.id_buku = ?
	`
	row := config.DB.QueryRow(query, id)
	b := &Buku{}
	err := row.Scan(&b.IdBuku, &b.JudulBuku, &b.Penulis, &b.IdGenre, &b.Gambar, &b.NamaGenre)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil 
		}
		return nil, err
	}
	return b, nil
}

// tambah data buku
func CreateBuku(b *Buku) error {
	query := `
		INSERT INTO buku (judul_buku, penulis, id_genre, gambar_buku)
		VALUES (?, ?, ?, ?)
	`
	res, err := config.DB.Exec(query, b.JudulBuku, b.Penulis, b.IdGenre, b.Gambar)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	b.IdBuku = uint(id)
	return nil
}

func UpdateBuku(b *Buku) error {
	query := `
		UPDATE buku 
		SET judul_buku = ?, penulis = ?, id_genre = ?, gambar_buku = ?
		WHERE id_buku = ?
	`
	_, err := config.DB.Exec(query, b.JudulBuku, b.Penulis, b.IdGenre, b.Gambar, b.IdBuku)
	return err
}

func DeleteBuku(id uint) error {
	sqlStr := "DELETE FROM buku WHERE id_buku = ?"
	_, err := config.DB.Exec(sqlStr, id)
	return err
}


