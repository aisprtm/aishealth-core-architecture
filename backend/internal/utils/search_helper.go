package utils

import (
	"fmt"
	"strings"

	"gorm.io/gorm/clause"
)

func TieredRelevanceOrder(columnName, cleanQuery string) clause.OrderBy {
	lowerQ := strings.ToLower(cleanQuery)
	prefixQ := lowerQ + "%"
	wordQ := "% " + lowerQ + "%"
	wildcardQ := "%" + lowerQ + "%"

	sql := fmt.Sprintf(`
		CASE 
			WHEN LOWER(%s) = ? THEN 1
			WHEN LOWER(%s) LIKE ? THEN 2
			WHEN LOWER(%s) LIKE ? THEN 3
			WHEN LOWER(%s) LIKE ? THEN 4
			ELSE 5
		END ASC,
		similarity(%s, ?) DESC,
		%s ASC
	`, columnName, columnName, columnName, columnName, columnName, columnName)

	return clause.OrderBy{
		Expression: clause.Expr{
			SQL:  sql,
			Vars: []interface{}{lowerQ, prefixQ, wordQ, wildcardQ, cleanQuery},
		},
	}
}
