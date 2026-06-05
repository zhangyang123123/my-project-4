package router

import (
	"lighthouse-maintenance/handlers"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		lighthouses := api.Group("/lighthouses")
		{
			lighthouses.GET("", handlers.GetLighthouses)
			lighthouses.GET("/:id", handlers.GetLighthouse)
			lighthouses.POST("", handlers.CreateLighthouse)
			lighthouses.PUT("/:id", handlers.UpdateLighthouse)
			lighthouses.DELETE("/:id", handlers.DeleteLighthouse)
		}

		equipments := api.Group("/equipments")
		{
			equipments.GET("", handlers.GetEquipments)
			equipments.GET("/:id", handlers.GetEquipment)
			equipments.POST("", handlers.CreateEquipment)
			equipments.PUT("/:id", handlers.UpdateEquipment)
			equipments.DELETE("/:id", handlers.DeleteEquipment)
		}

		records := api.Group("/maintenance-records")
		{
			records.GET("", handlers.GetMaintenanceRecords)
			records.GET("/:id", handlers.GetMaintenanceRecord)
			records.POST("", handlers.CreateMaintenanceRecord)
			records.PUT("/:id", handlers.UpdateMaintenanceRecord)
		}

		tasks := api.Group("/maintenance-tasks")
		{
			tasks.GET("/pending", handlers.GetPendingTasks)
			tasks.POST("/generate", handlers.GenerateTasks)
			tasks.PUT("/:id/complete", handlers.CompleteTask)
		}
	}
}
