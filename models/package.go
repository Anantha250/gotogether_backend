package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

// DayArray is a custom type that works with both JSON and PostgreSQL arrays
type DayArray []int32

type TripPackage struct {
	gorm.Model
	PassengerID           uint    `json:"passenger_id"`
	PickupLocationID      uint    `json:"pickup_location_id"`
	DropoffLocationID     uint    `json:"dropoff_location_id"`
	VehicleTypePreference string  `json:"vehicle_type_preference"` // "motorcycle" or "car"
	ScheduledTime         string  `json:"scheduled_time"`          // "HH:MM" e.g., "08:30"
	TotalPrice            float64 `json:"total_price"`
	Status                string  `json:"status"` // e.g., "active", "cancelled"

	Passenger      User     `gorm:"foreignKey:PassengerID"`
	PickupLocation Location `gorm:"foreignKey:PickupLocationID"`

	DropoffLocation Location `gorm:"foreignKey:DropoffLocationID"`
}

type PassengerPackage struct {
	gorm.Model
	PassengerID       uint      `json:"passenger_id"`
	Price             float64   `json:"price"`
	PickupLocationID  uint      `json:"pickup_location_id"`
	DropoffLocationID uint      `json:"dropoff_location_id"`
	Dates             DayArray  `gorm:"type:smallint[]" json:"dates"`
	Time              DailyTime `gorm:"type:time without time zone" json:"time"`
	Status            bool      `json:"status"` // e.g., "active", "cancelled"

	Passenger       User     `gorm:"foreignKey:PassengerID"`
	PickupLocation  Location `gorm:"foreignKey:PickupLocationID"`
	DropoffLocation Location `gorm:"foreignKey:DropoffLocationID"`
}

type DriverPackage struct {
	gorm.Model
	DriverID uint      `json:"driver_id"`
	PathID   uint      `json:"path_id"`
	Capacity int       `json:"capacity"`
	Dates    DayArray  `gorm:"type:smallint[]" json:"dates"`
	Time     DailyTime `gorm:"type:time without time zone" json:"time"`
	Status   bool      `json:"status"` // e.g., "active", "cancelled"

	Driver User `gorm:"foreignKey:DriverID"`
	Path   Path `gorm:"foreignKey:PathID"`
}

// Scan implements the sql.Scanner interface for reading from database
func (da *DayArray) Scan(value interface{}) error {
	if value == nil {
		*da = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		// Parse PostgreSQL array format: {1,2,3}
		str := string(v)
		str = strings.Trim(str, "{}")
		if str == "" {
			*da = DayArray{}
			return nil
		}

		parts := strings.Split(str, ",")
		result := make(DayArray, len(parts))
		for i, part := range parts {
			num, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil {
				return err
			}
			result[i] = int32(num)
		}
		*da = result
		return nil
	case string:
		// Handle string format from PostgreSQL: {1,2,3}
		str := strings.Trim(v, "{}")
		if str == "" {
			*da = DayArray{}
			return nil
		}

		parts := strings.Split(str, ",")
		result := make(DayArray, len(parts))
		for i, part := range parts {
			num, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil {
				return err
			}
			result[i] = int32(num)
		}
		*da = result
		return nil
	case pq.Int32Array:
		*da = DayArray(v)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into DayArray", value)
	}
}

// Value implements the driver.Valuer interface for writing to database
func (da DayArray) Value() (driver.Value, error) {
	if da == nil {
		return nil, nil
	}
	return pq.Int32Array(da).Value()
}

// MarshalJSON implements json.Marshaler interface
func (da DayArray) MarshalJSON() ([]byte, error) {
	return json.Marshal([]int32(da))
}

// UnmarshalJSON implements json.Unmarshaler interface
func (da *DayArray) UnmarshalJSON(data []byte) error {
	var days []int32
	if err := json.Unmarshal(data, &days); err != nil {
		return err
	}
	*da = DayArray(days)
	return nil
}

// DailyTime is a custom type that stores only time (HH:MM:SS) without date
type DailyTime time.Time

// Scan implements the sql.Scanner interface for reading from database
func (dt *DailyTime) Scan(value interface{}) error {
	if value == nil {
		*dt = DailyTime(time.Time{})
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		*dt = DailyTime(v)
		return nil
	case string:
		// Parse time string from database (HH:MM:SS format)
		t, err := time.Parse("15:04:05", v)
		if err != nil {
			// Try HH:MM format
			t, err = time.Parse("15:04", v)
			if err != nil {
				return err
			}
		}
		*dt = DailyTime(t)
		return nil
	default:
		return fmt.Errorf("cannot scan %T into DailyTime", value)
	}
}

// Value implements the driver.Valuer interface for writing to database
func (dt DailyTime) Value() (driver.Value, error) {
	t := time.Time(dt)
	if t.IsZero() {
		return nil, nil
	}
	// Return as time.Time but PostgreSQL will store only the time part
	return t, nil
}

// MarshalJSON implements json.Marshaler interface
func (dt DailyTime) MarshalJSON() ([]byte, error) {
	t := time.Time(dt)
	if t.IsZero() {
		return json.Marshal(nil)
	}
	// Return time in HH:MM:SS format
	return json.Marshal(t.Format("15:04:05"))
}

// UnmarshalJSON implements json.Unmarshaler interface
func (dt *DailyTime) UnmarshalJSON(data []byte) error {
	var timeStr string
	if err := json.Unmarshal(data, &timeStr); err != nil {
		return err
	}

	if timeStr == "" {
		*dt = DailyTime(time.Time{})
		return nil
	}

	// Try parsing different time formats
	formats := []string{"15:04:05", "15:04", "3:04:05 PM", "3:04 PM"}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			*dt = DailyTime(t)
			return nil
		}
	}

	return fmt.Errorf("unable to parse time: %s", timeStr)
}

// String returns the time in HH:MM:SS format
func (dt DailyTime) String() string {
	t := time.Time(dt)
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04:05")
}
