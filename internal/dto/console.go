package dto

import "time"

type CreateConsoleRequest struct {
	PlatformID      int64  `json:"platform_id" binding:"required,gt=0"`
	SerialNumber    string `json:"serial_number" binding:"required,max=100"`
	SecurityDeposit int64  `json:"security_deposit" binding:"required,gt=0"`
}

type ConsolePlatformResponse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type AdminConsoleResponse struct {
	ID              int64                   `json:"id"`
	Platform        ConsolePlatformResponse `json:"platform"`
	SerialNumber    string                  `json:"serial_number"`
	Availability    bool                    `json:"availability"`
	SecurityDeposit int64                   `json:"security_deposit"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

type UpdateConsoleRequest struct {
	SerialNumber    string `json:"serial_number" binding:"required,max=100"`
	SecurityDeposit int64  `json:"security_deposit" binding:"required,gt=0"`
}
