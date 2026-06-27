package models

import "github.com/google/uuid"

type User struct {
	Base
	Name         string    `gorm:"not null" json:"name"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Projects     []Project `gorm:"foreignKey:UserID" json:"projects,omitempty"`
}

type Project struct {
	Base
	UserID      uuid.UUID    `gorm:"type:uuid;not null" json:"user_id"`
	Name        string       `gorm:"not null" json:"name"`
	Description string       `json:"description"`
	AIProviders []AIProvider `gorm:"foreignKey:ProjectID" json:"ai_providers,omitempty"`
}

type AIProvider struct {
	Base
	ProjectID    uuid.UUID `gorm:"type:uuid;not null" json:"project_id"`
	ProviderName string    `gorm:"not null" json:"provider_name"`
	APIKey       string    `gorm:"not null" json:"api_key"` // Should be encrypted in production
	ModelName    string    `json:"model_name"`
}
