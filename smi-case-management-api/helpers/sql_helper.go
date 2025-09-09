package helpers

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ToSQLDateTimeString converts a time.Time pointer to a SQL-formatted date-time string pointer.
func ToSQLDateTimeString(t *time.Time) *string {
	if t != nil {
		result := t.Format("2006-01-02 15:04:05.000")
		return &result
	}
	return nil
}

// ParseSQLDateTimeString parses a SQL-formatted date-time string and returns the corresponding time.Time value.
func ParseSQLDateTimeString(dateTimeString string) (time.Time, error) {
	const layout = "2006-01-02 15:04:05"
	parsedTime, err := time.Parse(layout, dateTimeString)
	return parsedTime, err
}

// CurrentTime returns the current time as a time.Time pointer.
func CurrentTime() *time.Time {
	t := time.Now()
	return &t
}

func CommitOrRollbackTransaction(tx *sql.Tx) {
	err := recover()
	if err != nil {
		errorRollback := tx.Rollback()
		PanifIfError(errorRollback)
	} else {
		errorCommit := tx.Commit()
		PanifIfError(errorCommit)
	}
}

func BindParams(query string, params []interface{}) string {
	for _, param := range params {
		var replacement string
		switch v := param.(type) {
		case *string:
			if v != nil {
				replacement = fmt.Sprintf("'%s'", *v) // Dereferensi pointer
			} else {
				replacement = "NULL"
			}
		case string:
			replacement = fmt.Sprintf("'%s'", v)
		case int, int64, float64:
			replacement = fmt.Sprintf("%v", v)
		case nil:
			replacement = "NULL"
		default:
			replacement = fmt.Sprintf("'%v'", v)
		}
		query = strings.Replace(query, "?", replacement, 1)
	}
	return query
}

// Helper function to safely dereference pointers
func SafeDereference[T any](ptr *T) interface{} {
	if ptr == nil {
		return nil
	}
	return *ptr
}

// Helper function to handle dates safely
func SafeDate(date *time.Time) interface{} {
	if date == nil {
		return nil
	}
	return ToSQLDateTimeString(date)
}
