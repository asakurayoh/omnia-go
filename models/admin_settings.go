package models

import "go.laravel.com/model"

// AdminSettingsID is the ID of the only row of admin_settings.
const AdminSettingsID int64 = 1

// AdminSettings are the settings of the admin, which has no space to hold them.
type AdminSettings struct {
	model.Model

	ID       int64    `json:"id"`
	Language Language `json:"language"`
}

func (AdminSettings) TableName() string {
	return "admin_settings"
}
