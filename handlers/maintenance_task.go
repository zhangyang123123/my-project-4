package handlers

import (
	"fmt"
	"lighthouse-maintenance/database"
	"lighthouse-maintenance/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func GetPendingTasks(c *gin.Context) {
	var tasks []models.MaintenanceTask
	now := time.Now()

	if err := database.DB.Where("status = ? AND due_date <= ?", models.TaskStatusPending, now).
		Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "查询逾期任务失败"))
		return
	}
	for i := range tasks {
		tasks[i].Status = models.TaskStatusOverdue
		database.DB.Save(&tasks[i])
	}

	var pendingTasks []models.MaintenanceTask
	database.DB.Where("status = ?", models.TaskStatusPending).
		Preload("Equipment").Preload("Lighthouse").
		Order("due_date ASC").
		Find(&pendingTasks)

	var overdueTasks []models.MaintenanceTask
	database.DB.Where("status = ?", models.TaskStatusOverdue).
		Preload("Equipment").Preload("Lighthouse").
		Order("due_date ASC").
		Find(&overdueTasks)

	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"pending": pendingTasks,
		"overdue": overdueTasks,
	}))
}

func GenerateMaintenanceTasks() int {
	var equipments []models.Equipment
	database.DB.Preload("Lighthouse").Where("status = ?", models.EquipmentStatusNormal).Find(&equipments)

	now := time.Now()
	oneWeekLater := now.AddDate(0, 0, 7)
	generated := 0

	for _, equip := range equipments {
		var dueDate time.Time
		if equip.LastMaintenanceDate != nil {
			dueDate = equip.LastMaintenanceDate.AddDate(0, 0, equip.MaintenanceCycleDays)
		} else if equip.InstallDate != nil {
			dueDate = equip.InstallDate.AddDate(0, 0, equip.MaintenanceCycleDays)
		} else {
			continue
		}

		if dueDate.After(oneWeekLater) {
			continue
		}

		var existing models.MaintenanceTask
		result := database.DB.Where("equipment_id = ? AND status = ? AND date_trunc('day', due_date) = date_trunc('day', ?)",
			equip.ID, models.TaskStatusPending, dueDate).First(&existing)
		if result.RowsAffected > 0 {
			continue
		}

		status := models.TaskStatusPending
		if dueDate.Before(now) {
			status = models.TaskStatusOverdue
		}

		task := models.MaintenanceTask{
			EquipmentID:    equip.ID,
			LighthouseID:   equip.LighthouseID,
			DueDate:        dueDate,
			EquipmentType:  equip.Type,
			EquipmentName:  equip.Name,
			LighthouseName: equip.Lighthouse.Name,
			Status:         status,
		}

		if err := database.DB.Create(&task).Error; err != nil {
			continue
		}
		generated++
	}

	return generated
}

func GenerateTasks(c *gin.Context) {
	generated := GenerateMaintenanceTasks()
	fmt.Printf("[%s] 手动调用任务生成，新生成 %d 条任务\n", time.Now().Format("2006-01-02 15:04:05"), generated)
	c.JSON(http.StatusOK, models.SuccessResponse(gin.H{
		"generated_count": generated,
	}))
}

func CompleteTask(c *gin.Context) {
	id := c.Param("id")
	var task models.MaintenanceTask
	if err := database.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse(404, "任务不存在"))
		return
	}
	task.Status = models.TaskStatusCompleted
	if err := database.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, "更新任务状态失败"))
		return
	}
	c.JSON(http.StatusOK, models.SuccessResponse(task))
}
