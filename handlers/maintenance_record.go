package handlers

import (
	"lighthouse-maintenance/database"
	"lighthouse-maintenance/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetMaintenanceRecords(c *gin.Context) {
	var records []models.MaintenanceRecord
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	query := database.DB.Model(&models.MaintenanceRecord{})
	if lighthouseID := c.Query("lighthouse_id"); lighthouseID != "" {
		query = query.Where("lighthouse_id = ?", lighthouseID)
	}
	if equipmentType := c.Query("equipment_type"); equipmentType != "" {
		query = query.Joins("JOIN equipments ON equipments.id = maintenance_records.equipment_id").
			Where("equipments.type = ?", equipmentType)
	}
	if startDate := c.Query("start_date"); startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			query = query.Where("maintenance_date >= ?", t)
		}
	}
	if endDate := c.Query("end_date"); endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			query = query.Where("maintenance_date <= ?", t.Add(24*time.Hour))
		}
	}

	var total int64
	query.Count(&total)

	offset := (page - 1) * perPage
	if err := query.Preload("Equipment").Preload("Lighthouse").
		Offset(offset).Limit(perPage).Order("maintenance_date DESC").
		Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "查询维保记录失败"))
		return
	}

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Code:    0,
		Message: "success",
		Data:    records,
		Total:   total,
		Page:    page,
		PerPage: perPage,
	})
}

func GetMaintenanceRecord(c *gin.Context) {
	id := c.Param("id")
	var record models.MaintenanceRecord
	if err := database.DB.Preload("Equipment").Preload("Lighthouse").First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "维保记录不存在"))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(record))
}

func CreateMaintenanceRecord(c *gin.Context) {
	var req models.CreateMaintenanceRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误: "+err.Error()))
		return
	}

	maintenanceDate, err := time.Parse("2006-01-02", req.MaintenanceDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "日期格式错误，应为YYYY-MM-DD"))
		return
	}

	var equipment models.Equipment
	if err := database.DB.Preload("Lighthouse").First(&equipment, req.EquipmentID).Error; err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "关联的设备不存在"))
		return
	}

	record := models.MaintenanceRecord{
		EquipmentID:     req.EquipmentID,
		LighthouseID:    equipment.LighthouseID,
		MaintenanceDate: maintenanceDate,
		Items:           req.Items,
		IssuesFound:     req.IssuesFound,
		PartsReplaced:   req.PartsReplaced,
		Technician:      req.Technician,
		Remarks:         req.Remarks,
	}

	tx := database.DB.Begin()
	if err := tx.Create(&record).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "创建维保记录失败"))
		return
	}

	equipment.LastMaintenanceDate = &maintenanceDate
	if err := tx.Save(&equipment).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "更新设备维保日期失败"))
		return
	}

	var pendingTasks []models.MaintenanceTask
	tx.Where("equipment_id = ? AND status = ?", req.EquipmentID, models.TaskStatusPending).Find(&pendingTasks)
	for i := range pendingTasks {
		pendingTasks[i].Status = models.TaskStatusCompleted
		tx.Save(&pendingTasks[i])
	}

	tx.Commit()

	database.DB.Preload("Equipment").Preload("Lighthouse").First(&record, record.ID)
	c.JSON(http.StatusCreated, models.SuccessResponse(record))
}

func UpdateMaintenanceRecord(c *gin.Context) {
	id := c.Param("id")
	var record models.MaintenanceRecord
	if err := database.DB.First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "维保记录不存在"))
		return
	}
	if err := c.ShouldBindJSON(&record); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "请求参数错误: "+err.Error()))
		return
	}
	if err := database.DB.Save(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "更新维保记录失败"))
		return
	}
	database.DB.Preload("Equipment").Preload("Lighthouse").First(&record, record.ID)
	c.JSON(http.StatusOK, models.SuccessResponse(record))
}
