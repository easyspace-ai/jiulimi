package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONB is a custom type for GORM JSONB fields
type JSONB map[string]interface{}

// Value implements driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("JSONB: expected []byte, got %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// ToJSONB converts any value to JSONB
func ToJSONB(v interface{}) JSONB {
	data, _ := json.Marshal(v)
	var m JSONB
	_ = json.Unmarshal(data, &m)
	return m
}

// FromJSONB converts JSONB to a struct
func FromJSONB[T any](j JSONB) (T, error) {
	var result T
	data, err := json.Marshal(j)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}
