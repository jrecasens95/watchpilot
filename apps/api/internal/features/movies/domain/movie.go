package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type StringList []string

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}

	value, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}

	return string(value), nil
}

func (s *StringList) Scan(value any) error {
	if value == nil {
		*s = StringList{}
		return nil
	}

	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("unsupported StringList value: %T", value)
	}

	return json.Unmarshal(raw, s)
}

type Movie struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	PlexID    string     `json:"plexId" gorm:"uniqueIndex;not null"`
	Title     string     `json:"title" gorm:"not null"`
	Year      int        `json:"year"`
	Summary   string     `json:"summary"`
	Duration  int        `json:"duration"`
	Genres    StringList `json:"genres" gorm:"type:jsonb;not null;default:'[]'"`
	Actors    StringList `json:"actors" gorm:"type:jsonb;not null;default:'[]'"`
	Directors StringList `json:"directors" gorm:"type:jsonb;not null;default:'[]'"`
	Rating    float64    `json:"rating"`
	Watched   bool       `json:"watched" gorm:"not null;default:false"`
	AddedAt   time.Time  `json:"addedAt"`
	PosterURL string     `json:"posterUrl"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}
