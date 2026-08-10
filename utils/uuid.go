package utils
// utils/uuid.go


import (
    "github.com/google/uuid"
)

// GenerateUUID generates a V4 UUID string
func GenerateUUID() string {
    return uuid.New().String()
}

// GenerateUUIDs generates multiple UUIDs
func GenerateUUIDs(count int) []string {
    uuids := make([]string, count)
    for i := 0; i < count; i++ {
        uuids[i] = uuid.New().String()
    }
    return uuids
}

// IsValidUUID checks if string is valid UUID
func IsValidUUID(u string) bool {
    _, err := uuid.Parse(u)
    return err == nil
}

// MustParseUUID parses UUID string, panics on error (use only in tests/seeds)
func MustParseUUID(u string) uuid.UUID {
    parsed, err := uuid.Parse(u)
    if err != nil {
        panic("invalid UUID: " + u)
    }
    return parsed
}

// NullUUID handles nullable UUID fields
type NullUUID struct {
    UUID  string
    Valid bool
}