package handlers

import (
	"lighthouse-maintenance/database"
	"lighthouse-maintenance/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetEquipments(c *gin.Context) {
	var equipments []models.Equipment
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	query := database.DB.Model(&models.Equipment{})
	if lighthouseID := c.Query("lighthouse_id"); lighthouseID != "" {
		query = query.Where("lighthouse_id = ?", lighthouseID)
	}
	if equipType := c.Query("type"); equipType != "" {
		query = query.Where("type = ?", equipType)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	offset := (page - 1) * perPage
	if err := query.Preload("Lighthouse").Offset(offset).Limit(perPage).Order("id ASC").Find(&equipments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "查询设备列表失败"))
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    0,
		Message: "success",
		Data:    equipments,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	})
}

func GetEquipment(c *gin.Context) {
	id := c.Param("id")
	var equipment models.Equipment
	if err := database.DB.Preload("Lighthouse").First(&equipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "设备不存在"))
		return
	}

	var records []models.MaintenanceRecord
	database.DB.Where("equipment_id = ?", id).Order("maintenance_date DESC").Limit(10).Find(&records)

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"equipment":          equipment,
		"recent_maintenance": records,
	}))
}

func CreateEquipment(c *gin.Context) {
	var equipment models.Equipment
	if err := c.ShouldBindJSON(&equipment); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误: "+err.Error()))
		return
	}

	if equipment.MaintenanceCycleDays == 0 {
		if cycle, ok := models.DefaultMaintenanceCycles[equipment.Type]; ok {
			equipment.MaintenanceCycleDays = cycle
		} else {
			equipment.MaintenanceCycleDays = 90
		}
	}

	if equipment.Status == "" {
		equipment.Status = models.EquipmentStatusNormal
	}

	var lighthouse models.Lighthouse
	if err := database.DB.First(&lighthouse, equipment.LighthouseID).Error; err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "关联的灯塔不存在"))
		return
	}

	if err := database.DB.Create(&equipment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "创建设备失败"))
		return
	}

	database.DB.Preload("Lighthouse").First(&equipment, equipment.ID)
	c.JSON(http.StatusCreated, models.SuccessResponse(equipment))
}

func UpdateEquipment(c *gin.Context) {
	id := c.Param("id")
	var equipment models.Equipment
	if err := database.DB.First(&equipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "设备不存在"))
		return
	}
	if err := c.ShouldBindJSON(&equipment); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误: "+err.Error()))
		return
	}
	if err := database.DB.Save(&equipment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "更新设备失败"))
		return
	}
	database.DB.Preload("Lighthouse").First(&equipment, equipment.ID)
	c.JSON(http.StatusOK, models.SuccessResponse(equipment))
}

func DeleteEquipment(c *gin.Context) {
	id := c.Param("id")
	var equipment models.Equipment
	if err := database.DB.First(&equipment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "设备不存在"))
		return
	}
	if err := database.DB.Delete(&equipment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "删除设备失败"))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(nil))
}
