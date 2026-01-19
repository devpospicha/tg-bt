package dtos

import "time"

type CreateUserRequestDTO struct {
	ChatID      string  `json:"chat_id"`      // Chat identifier
	AccountName string  `json:"account_name"` // Name of the account
	RequestType string  `json:"request_type"` // Type of request
	StartTime   string  `json:"start_time"`   // Start time of request
	EndTime     string  `json:"end_time"`     // End time of request
	Status      string  `json:"status"`       // Status of request
	AllowTime   float64 `json:"allow_time"`   // Allowed time
	TotalTime   float64 `json:"total_time"`   // Total time consumed
	Message     string  `json:"message"`      // Additional message
	BotName     string  `json:"bot_name"`
	Bank        string
}

type UpdateUserRequestDTO struct {
	ID          uint    `json:"id"`           // ID of the user request to update
	ChatID      string  `json:"chat_id"`      // Chat identifier
	AccountName string  `json:"account_name"` // Name of the account
	RequestType string  `json:"request_type"` // Type of request
	StartTime   string  `json:"start_time"`   // Start time of request
	EndTime     string  `json:"end_time"`     // End time of request
	TotalTime   float64 `json:"total_time"`   // Total time consumed
	Status      string  `json:"status"`       // Status of request
	AllowTime   float64 `json:"allow_time"`   // Allowed time
	Message     string  `json:"message"`      // Additional message
	BotName     string  `json:"bot_name"`
}

// ResponseUserRequestDTO represents
type ResponseUserRequestDTO struct {
	ID          uint      `json:"id"`
	ChatID      string    `json:"chat_id"`      // Chat identifier
	AccountName string    `json:"account_name"` // Name of the account
	RequestType string    `json:"request_type"` // Type of request
	StartTime   string    `json:"start_time"`   // Start time of request
	EndTime     string    `json:"end_time"`     // End time of request
	TotalTime   float64   `json:"total_time"`   // Total time consumed
	Status      string    `json:"status"`       // Status of request
	AllowTime   float64   `json:"allow_time"`   // Allowed time
	Message     string    `json:"message"`      // Additional message
	BotName     string    `json:"bot_name"`
	CreatedAt   time.Time `json:"created_at"` // Timestamp when the request was created
	UpdatedAt   time.Time `json:"updated_at"` // Timestamp when the request was last updated
}

type UserRequestFilter struct {
	ID          uint   `json:"id"`
	AccountName string `json:"account_name" binding:"required"`
	ChatID      string `json:"chat_id"`
	Status      string `json:"status"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
}

// CreateRequestSettingDTO represents the Data Transfer Object for creating a RequestSetting.
type CreateRequestSettingDTO struct {
	Name       string  `json:"name"`        // Name of the request setting
	TimeRest   float64 `json:"time_rest"`   // Time rest value
	ButtonType string  `json:"button_type"` // Type of button
	BotName    string  `json:"bot_name"`    // Type of button
	Status     string  `json:"status"`      // Status of the setting
	OrderNo    int     `json:"order_no"`    // Order number
}

// UpdateRequestSettingDTO represents the Data Transfer Object for updating a RequestSetting.
type UpdateRequestSettingDTO struct {
	ID         uint    `json:"id"`          // ID of the request setting to update
	Name       string  `json:"name"`        // Name of the request setting
	TimeRest   float64 `json:"time_rest"`   // Time rest value
	ButtonType string  `json:"button_type"` // Type of button
	BotName    string  `json:"bot_name"`
	Status     string  `json:"status"`   // Status of the setting
	OrderNo    int     `json:"order_no"` // Order number
}

// ResponseRequestSettingDTO
type ResponseRequestSettingDTO struct {
	ID         uint      `json:"id"`          // ID of the request setting
	Name       string    `json:"name"`        // Name of the request setting
	TimeRest   float64   `json:"time_rest"`   // Time rest value
	ButtonType string    `json:"button_type"` // Type of button
	BotName    string    `json:"bot_name"`
	Status     string    `json:"status"`     // Status of the setting
	OrderNo    int       `json:"order_no"`   // Order number
	CreatedAt  time.Time `json:"created_at"` // Creation timestamp
	UpdatedAt  time.Time `json:"updated_at"` // Last updated timestamp
}

type BulkDeleteRequestDTO struct {
	ID []uint `json:"id"` // List of IDs to delete
}
