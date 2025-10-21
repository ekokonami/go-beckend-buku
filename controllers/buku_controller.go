package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"os" 

	"go-backend-buku/models"
	"github.com/gin-gonic/gin"
)

// mengambil semua data buku
func GetAllBuku(c *gin.Context) {
	bukus, err := models.GetAllBuku() 
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bukus)
}

// mengambil buku berdasarkan ID
func GetBukuByID(c *gin.Context) {
	idParam := c.Param("id")         
	id, err := strconv.Atoi(idParam)     
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	buku, err := models.GetByIDBuku(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if buku == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Buku tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, buku)
}

// create data buku
func CreateBuku(c *gin.Context) {
	// Ambil data dari form
	judul := c.PostForm("judul_buku")
	penulis := c.PostForm("penulis")
	nama_genre := c.PostForm("nama_genre")
	idGenreStr := c.PostForm("id_genre")

	// Validasi form
	if judul == "" || penulis == "" || idGenreStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Semua field wajib diisi"})
		return
	}

	// Konversi idGenre ke int
	idGenre, err := strconv.Atoi(idGenreStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_genre tidak valid"})
		return
	}

	// Upload file gambar
	file, err := c.FormFile("gambar_buku")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gambar wajib diunggah"})
		return
	}

	// Simpan file ke folder public/images
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename) // nama unik
	path := "public/images/" + filename
	if err := c.SaveUploadedFile(file, path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan gambar"})
		return
	}

	// Buat struct Buku
	b := models.Buku{
		JudulBuku: judul,
		Penulis:   penulis,
		IdGenre:   uint(idGenre),
		Gambar:    filename,
		NamaGenre: nama_genre,
	}

	// Simpan ke database
	if err := models.CreateBuku(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	genre, _ := models.GetByID(b.IdGenre)
	if genre != nil {
		b.NamaGenre = genre.NamaGenre
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Buku berhasil ditambahkan",
		"data":    b,
	})
}

func UpdateBuku(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	// Ambil data dari form
	judul := c.PostForm("judul_buku")
	penulis := c.PostForm("penulis")
	idGenreStr := c.PostForm("id_genre")

	if judul == "" || penulis == "" || idGenreStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Semua field wajib diisi"})
		return
	}

	idGenre, err := strconv.Atoi(idGenreStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_genre tidak valid"})
		return
	}

	// Ambil data buku lama dari database
	oldBuku, err := models.GetByIDBuku(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data buku lama"})
		return
	}
	if oldBuku == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku tidak ditemukan"})
		return
	}

	// Cek apakah ada file gambar baru diupload
	file, err := c.FormFile("gambar_buku")
	var filename string
	if err == nil {
		// Jika ada gambar baru, hapus gambar lama
		oldPath := "public/images/" + oldBuku.Gambar
		_ = os.Remove(oldPath)

		// Simpan gambar baru
		filename = fmt.Sprintf("%d_%s", time.Now().Unix(), file.Filename)
		newPath := "public/images/" + filename

		if err := c.SaveUploadedFile(file, newPath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan gambar baru"})
			return
		}
	} else {
		filename = oldBuku.Gambar
	}

	// Buat struct Buku baru untuk update
	b := models.Buku{
		IdBuku:    uint(id),
		JudulBuku: judul,
		Penulis:   penulis,
		IdGenre:   uint(idGenre),
		Gambar:    filename,
	}

	// Update di database
	if err := models.UpdateBuku(&b); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Ambil nama genre terbaru
	genre, _ := models.GetByID(b.IdGenre)
	if genre != nil {
		b.NamaGenre = genre.NamaGenre
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Buku berhasil diperbarui",
		"data":    b,
	})
}

func DeleteBuku(c *gin.Context) {
	// Ambil ID dari URL param
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}
	// Ambil data buku dulu (untuk tahu nama file gambarnya)
	buku, err := models.GetByIDBuku(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Buku tidak ditemukan"})
		return
	}
	// Hapus data dari database
	if err := models.DeleteBuku(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Hapus file gambar jika ada
	if buku.Gambar != "" {
		filePath := fmt.Sprintf("public/images/%s", buku.Gambar)
		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			// Abaikan error jika file memang sudah tidak ada
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus gambar"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Buku berhasil dihapus",
	})
}



