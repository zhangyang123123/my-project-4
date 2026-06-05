package models

import "time"

const (
	TaskStatusPending   = "pending"
	TaskStatusCompleted = "completed"
	TaskStatusOverdue   = "overdue"
)

type MaintenanceTask struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	EquipmentID    uint       `json:"equipment_id" gorm:"not null;index"`
	Equipment      Equipment  `json:"equipment" gorm:"foreignKey:EquipmentID"`
	LighthouseID   uint       `json:"lighthouse_id" gorm:"not null;index"`
	Lighthouse     Lighthouse `json:"lighthouse" gorm:"foreignKey:LighthouseID"`
	DueDate        time.Time  `json:"due_date" gorm:"not null"`
	EquipmentType  string     `json:"equipment_type"`
	EquipmentName  string     `json:"equipment_name"`
	LighthouseName string     `json:"lighthouse_name"`
	Status         string     `json:"status" gorm:"not null;default:'pending';index"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (MaintenanceTask) TableName() string {
	return "maintenance_tasks"
}
