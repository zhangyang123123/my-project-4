package main

import (
	"fmt"
	"lighthouse-maintenance/config"
	"lighthouse-maintenance/database"
	"lighthouse-maintenance/handlers"
	"lighthouse-maintenance/models"
	"lighthouse-maintenance/router"
	"lighthouse-maintenance/scheduler"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if err := database.Connect(cfg); err != nil {
		panic(fmt.Sprintf("数据库连接失败: %v", err))
	}

	sqlDB, _ := database.DB.DB()
	defer sqlDB.Close()

	database.DB.AutoMigrate(
		&models.Lighthouse{},
		&models.Equipment{},
		&models.MaintenanceRecord{},
		&models.MaintenanceTask{},
	)

	c := scheduler.Start()
	defer c.Stop()

	generated := handlers.GenerateMaintenanceTasks()
	fmt.Printf("[%s] 服务启动时首次生成 %d 条维保任务\n",
		time.Now().Format("2006-01-02 15:04:05"), generated)

	r := gin.Default()
	router.Setup(r)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	fmt.Printf("灯塔维保管理系统启动，监听端口 %s\n", cfg.ServerPort)
	if err := r.Run(addr); err != nil {
		panic(fmt.Sprintf("服务启动失败: %v", err))
	}
}
