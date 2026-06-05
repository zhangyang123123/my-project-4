package models

import "time"

type MaintenanceRecord struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	EquipmentID     uint       `json:"equipment_id" gorm:"not null;index"`
	Equipment       Equipment  `json:"equipment" gorm:"foreignKey:EquipmentID"`
	LighthouseID    uint       `json:"lighthouse_id" gorm:"not null;index"`
	Lighthouse      Lighthouse `json:"lighthouse" gorm:"foreignKey:LighthouseID"`
	MaintenanceDate time.Time  `json:"maintenance_date" gorm:"not null"`
	Items           string     `json:"items"`
	IssuesFound     string     `json:"issues_found"`
	PartsReplaced   string     `json:"parts_replaced"`
	Technician      string     `json:"technician"`
	Remarks         string     `json:"remarks"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (MaintenanceRecord) TableName() string {
	return "maintenance_records"
}

type CreateMaintenanceRecordRequest struct {
	EquipmentID     uint   `json:"equipment_id" binding:"required"`
	MaintenanceDate string `json:"maintenance_date" binding:"required"`
	Items           string `json:"items"`
	IssuesFound     string `json:"issues_found"`
	PartsReplaced   string `json:"parts_replaced"`
	Technician      string `json:"technician" binding:"required"`
	Remarks         string `json:"remarks"`
}
