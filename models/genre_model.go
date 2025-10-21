package models

import (
	"go-backend-buku/config"
	"database/sql" 
)

// Genre struct
type Genre struct {
	IdGenre   uint   `json:"id_genre"`    // auto increment
	NamaGenre string `json:"nama_genre"`  // varchar
}

// ambil semua genre
func GetAllGenre() ([]Genre, error) {
	rows, err := config.DB.Query("SELECT * FROM genre ORDER BY id_genre DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []Genre
	for rows.Next() {
		g := Genre{}
		if err := rows.Scan(&g.IdGenre, &g.NamaGenre); err != nil {
			return nil, err
		}
		genres = append(genres, g)
	}
	return genres, nil
}

// ambil genre berdasarkan ID
func GetByID(id uint) (*Genre, error) {
	row := config.DB.QueryRow("SELECT * FROM genre WHERE id_genre = ?", id)
	g := &Genre{}
	err := row.Scan(&g.IdGenre, &g.NamaGenre)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // tidak ada data
		}
		return nil, err
	}
	return g, nil
}

// tambah data genre
func Create(g *Genre) error {
	res, err := config.DB.Exec("INSERT INTO genre (nama_genre) VALUES (?)", g.NamaGenre)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	g.IdGenre = uint(id)
	return nil
}

// update genre berdasarkan ID
func Update(g Genre) error {
	sqlStr := "UPDATE genre SET nama_genre = ? WHERE id_genre = ?"
	_, err := config.DB.Exec(sqlStr, g.NamaGenre, g.IdGenre)
	return err
}

// hapus genre berdasarkan ID
func Delete(id uint) error {
	sqlStr := "DELETE FROM genre WHERE id_genre = ?"
	_, err := config.DB.Exec(sqlStr, id)
	return err
}
