// controllers/barang_controller.go
package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"inventaris-backend/config"
	"inventaris-backend/models"
)

func parseBarangID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("id barang tidak valid")
	}
	return uint(id), nil
}

func GetBarang(c *gin.Context) {
	var barang []models.Barang
	config.DB.Find(&barang)
	c.JSON(http.StatusOK, barang)
}

func CreateBarang(c *gin.Context) {
	var input models.Barang
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

// UpdateBarang (PUT)
func UpdateBarang(c *gin.Context) {
	id, err := parseBarangID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var barang models.Barang

	// Cek apakah barang ada
	if err := config.DB.First(&barang, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	// Bind input baru
	var input models.Barang
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Model(&barang).Updates(input)
	c.JSON(http.StatusOK, barang)
}

// DeleteBarang (DELETE)
func DeleteBarang(c *gin.Context) {
	id, err := parseBarangID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var barang models.Barang

	if err := config.DB.First(&barang, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Barang tidak ditemukan"})
		return
	}

	config.DB.Delete(&barang)
	c.JSON(http.StatusOK, gin.H{"message": "Barang berhasil dihapus"})
}