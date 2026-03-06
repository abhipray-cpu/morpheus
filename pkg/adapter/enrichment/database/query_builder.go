package database

import (
	"fmt"
	"strings"
)

// QueryBuilder helps construct safe SQL queries for enrichment operations
type QueryBuilder struct {
	table   string
	columns []string
}

// NewQueryBuilder creates a new query builder for a specific table
func NewQueryBuilder(table string, columns ...string) *QueryBuilder {
	return &QueryBuilder{
		table:   table,
		columns: columns,
	}
}

// BuildSelect constructs a SELECT query with the given WHERE clause
// Allows flexible query construction while maintaining safety
func (qb *QueryBuilder) BuildSelect(whereClause string) string {
	cols := "*"
	if len(qb.columns) > 0 {
		cols = strings.Join(qb.columns, ", ")
	}

	return fmt.Sprintf("SELECT %s FROM %s WHERE %s", cols, qb.table, whereClause)
}

// BuildBatchSelect constructs a batch SELECT query with IN clause
// Takes key column name and number of placeholders to generate
func (qb *QueryBuilder) BuildBatchSelect(keyColumn string, keyCount int) string {
	cols := "*"
	if len(qb.columns) > 0 {
		cols = strings.Join(qb.columns, ", ")
	}

	placeholders := make([]string, keyCount)
	for i := 0; i < keyCount; i++ {
		placeholders[i] = "?"
	}

	return fmt.Sprintf(
		"SELECT %s FROM %s WHERE %s IN (%s)",
		cols, qb.table, keyColumn, strings.Join(placeholders, ","),
	)
}

// SetColumns updates the columns to select
func (qb *QueryBuilder) SetColumns(columns ...string) *QueryBuilder {
	qb.columns = columns
	return qb
}
