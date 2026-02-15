package store

import (
	"database/sql/driver"
	"strings"
	"time"
)

const (
	quotationMark  = byte(34) // ковычка "
	null           = "null"
	dateTimeLayout = "2006-01-02T15:04:05-07:00"
	dateLayout     = "2006-01-02"
)

// DateTime - кастомный формат времени
type DateTime struct {
	time.Time
}

// MarshalJSON - json.Marshaler
func (dt DateTime) MarshalJSON() ([]byte, error) {
	if dt.IsZero() {
		return []byte(null), nil
	}
	return append(dt.Time.AppendFormat([]byte{quotationMark}, dateTimeLayout), quotationMark), nil

}

// UnmarshalJSON - json.Unmarshaler
func (dt *DateTime) UnmarshalJSON(b []byte) (err error) {
	if s := string(b); strings.Compare(s, null) != 0 {
		dt.Time, err = time.Parse(dateTimeLayout, strings.Trim(s, `"`))
	}
	return
}

// Value - интерфейм sql.Valuer
func (dt DateTime) Value() (driver.Value, error) {
	if dt.IsZero() {
		return nil, nil
	}
	return dt.Time, nil
}

// Scan - реализация интерфейса https://pkg.go.dev/database/sql#Scanner
func (dt *DateTime) Scan(value interface{}) error {
	if value == nil || dt == nil {
		return nil
	}
	if t, ok := value.(time.Time); dt != nil && ok {
		dt.Time = t
	}
	return nil
}
