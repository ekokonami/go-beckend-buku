package controllers

import (
	"go-backend-buku/models"
	"net/http"
	"github.com/gin-gonic/gin"
	"strconv"
)

// mengambil semua data genre
func GetAllGenre(c *gin.Context) {
	genres, err := models.GetAllGenre() // panggil fungsi model
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  
	c.JSON(http.StatusOK, genres)
}

// mengambil genre berdasarkan ID
func GetGenreByID(c *gin.Context) {
	idParam := c.Param("id")             // ambil dari URL param
	id, err := strconv.Atoi(idParam)     // ubah string ke int
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	genre, err := models.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if genre == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Genre tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, genre)
}

// create data genre
func CreateGenre(c *gin.Context) {
	nama := c.PostForm("nama_genre")
	if nama == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nama_genre tidak boleh kosong"})
		return
	}
	g := models.Genre{NamaGenre: nama}
	if err := models.Create(&g); err != nil { // perhatikan: pass pointer
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Genre berhasil dibuat", "data": g})
}

// update data genre
func UpdateGenre(c *gin.Context) {
	// Ambil ID dari URL param
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	nama := c.PostForm("nama_genre")
	if nama == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nama_genre tidak boleh kosong"})
		return
	}
	// Buat struct Genre
	g := models.Genre{
		IdGenre:   uint(id),
		NamaGenre: nama,
	}
	// Panggil model update
	if err := models.Update(g); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Genre berhasil diupdate", "data": g})
}

func DeleteGenre(c *gin.Context) {
	// Ambil ID dari URL param
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	if err := models.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Genre berhasil dihapus"})
}


