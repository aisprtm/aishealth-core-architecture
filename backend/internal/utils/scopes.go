package utils

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

func FuzzySearch(query string, columns ...string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if query == "" || len(columns) == 0 {
			return db
		}

		var conditions []string
		var args []interface{}

		likeQuery := "%" + query + "%"

		for _, col := range columns {
			conditions = append(conditions, fmt.Sprintf("%s ILIKE ?", col))
			args = append(args, likeQuery)

			conditions = append(conditions, fmt.Sprintf("similarity(%s, ?::text) > 0.15", col))
			args = append(args, query)
		}

		queryString := strings.Join(conditions, " OR ")
		return db.Where(fmt.Sprintf("(%s)", queryString), args...)
	}
}
