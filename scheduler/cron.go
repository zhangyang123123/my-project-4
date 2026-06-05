package scheduler

import (
	"fmt"
	"lighthouse-maintenance/handlers"
	"time"

	"github.com/robfig/cron/v3"
)

func Start() *cron.Cron {
	c := cron.New(cron.WithSeconds())

	c.AddFunc("0 0 1 * * ?", func() {
		generated := handlers.GenerateMaintenanceTasks()
		fmt.Printf("[%s] 定时任务执行完成，新生成 %d 条维保任务\n",
			time.Now().Format("2006-01-02 15:04:05"), generated)
	})

	c.Start()

	fmt.Printf("[%s] 定时任务调度器已启动，每天凌晨 01:00 自动生成维保任务\n",
		time.Now().Format("2006-01-02 15:04:05"))

	return c
}
