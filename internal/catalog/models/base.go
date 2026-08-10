// models/base.go
package models
import (
    "database/sql/driver"
    "encoding/json"
    "errors"
    "time"

    "github.com/google/uuid"
    "gorm.io/gorm"
)

// ============================================
// UUID Generator
// ============================================

// GenerateUUID generates a new UUID string
func GenerateUUID() string {
    return uuid.New().String()
}

// BeforeCreate hook example (can be embedded)
type BaseModel struct {
    ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
    if b.ID == "" {
        b.ID = GenerateUUID()
    }
    return nil
}

// ============================================
// Custom Types
// ============================================

// JSONMap for flexible JSON storage
type JSONMap map[string]interface{}

func (j JSONMap) Value() (driver.Value, error) {
    if j == nil {
        return nil, nil
    }
    return json.Marshal(j)
}

func (j *JSONMap) Scan(value interface{}) error {
    if value == nil {
        *j = nil
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        return errors.New("type assertion to []byte failed")
    }
    return json.Unmarshal(bytes, j)
}

// StringArray for text[] columns
type StringArray []string

func (s StringArray) Value() (driver.Value, error) {
    if s == nil {
        return nil, nil
    }
    return json.Marshal(s)
}

func (s *StringArray) Scan(value interface{}) error {
    if value == nil {
        *s = nil
        return nil
    }
    bytes, ok := value.([]byte)
    if !ok {
        // PostgreSQL returns as string representation
        str, ok := value.(string)
        if !ok {
            return errors.New("type assertion to []byte or string failed")
        }
        bytes = []byte(str)
    }
    return json.Unmarshal(bytes, s)
}

// ============================================
// Reusable UUID ID Model
// ============================================

type UUIDBaseModel struct {
    ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

func (u *UUIDBaseModel) BeforeCreate(tx *gorm.DB) error {
    if u.ID == "" {
        u.ID = GenerateUUID()
    }
    return nil
}