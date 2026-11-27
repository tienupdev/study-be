// Package model defines the domain types mapped to the database tables.
package model

import "time"

// Patient represents a single study participant (table patients).
type Patient struct {
	ID          int64     `json:"id"`
	PatientCode string    `json:"patient_code"`
	FullName    string    `json:"full_name"`
	DateOfBirth time.Time `json:"date_of_birth"`
	Gender      string    `json:"gender"`
	Address     string    `json:"address"`
	Phone       string    `json:"phone"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PatientPhoto represents one record attached to a patient at a given time point
// and category (table patient_records).
//
// The category distinguishes the three record kinds that share the same time
// points: "patient" (patient photos), "prescription" (prescription photos) and
// "serum_zinc" (serum-zinc images). For serum_zinc, the `data` column now holds
// a numeric value (as text) instead of an image URL.
//
// The `data` column can be either a public URL path (for patient and
// prescription categories) or a numeric string (for serum_zinc).
type PatientPhoto struct {
	ID        int64     `json:"id"`
	PatientID int64     `json:"patient_id"`
	Category  string    `json:"category"`
	TimePoint string    `json:"time_point"`
	Data      string    `json:"data"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// ValidTimePoints lists the allowed values for the time_point column.
var ValidTimePoints = map[string]bool{
	"before_treatment": true,
	"week_4":           true,
	"week_8":           true,
	"week_12":          true,
}

// ValidCategories lists the allowed values for the category column.
var ValidCategories = map[string]bool{
	"patient":      true,
	"prescription": true,
	"serum_zinc":   true,
}
