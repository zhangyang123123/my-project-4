package models

import "time"

const (
	EquipmentTypeFresnelLens       = "fresnel_lens"
	EquipmentTypeLamp              = "lamp"
	EquipmentTypeRotationMechanism = "rotation_mechanism"
	EquipmentTypePowerSystem       = "power_system"

	EquipmentStatusNormal     = "normal"
	EquipmentStatusDeprecated = "deprecated"
	EquipmentStatusDamaged    = "damaged"
)

type Equipment struct {
	ID                   uint       `json:"id" gorm:"primaryKey"`
	LighthouseID         uint       `json:"lighthouse_id" gorm:"not null;index"`
	Lighthouse           Lighthouse `json:"lighthouse" gorm:"foreignKey:LighthouseID"`
	Type                 string     `json:"type" gorm:"not null;index"`
	Name                 string     `json:"name" gorm:"not null"`
	Manufacturer         string     `json:"manufacturer"`
	Model                string     `json:"model"`
	InstallDate          *time.Time `json:"install_date"`
	DesignLifeYears      int        `json:"design_life_years"`
	LastMaintenanceDate  *time.Time `json:"last_maintenance_date"`
	MaintenanceCycleDays int        `json:"maintenance_cycle_days" gorm:"not null"`
	Status               string     `json:"status" gorm:"not null;default:'normal'"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func (Equipment) TableName() string {
	return "equipments"
}

var DefaultMaintenanceCycles = map[string]int{
	EquipmentTypeFresnelLens:       180,
	EquipmentTypeLamp:              90,
	EquipmentTypeRotationMechanism: 30,
	EquipmentTypePowerSystem:       60,
}
