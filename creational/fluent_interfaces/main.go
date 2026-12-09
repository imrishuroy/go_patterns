package main

import (
	"errors"
	"fmt"
	"strings"
)

// QueryBuilder assembles a SQL SELECT statement piece by piece.
// Every builder method returns the same pointer so calls can be chained.
type QueryBuilder struct {
	table      string
	fields     []string
	conditions []string
	orderBy    string
	limit      int
}

// NewQuery returns an empty QueryBuilder.
func NewQuery() *QueryBuilder {
	return &QueryBuilder{}
}

// From sets the target table.
func (q *QueryBuilder) From(table string) *QueryBuilder {
	q.table = table
	return q
}

// Select adds column names to the SELECT list. Multiple calls accumulate.
func (q *QueryBuilder) Select(fields ...string) *QueryBuilder {
	q.fields = append(q.fields, fields...)
	return q
}

// Where appends a condition. Multiple calls are joined with AND.
func (q *QueryBuilder) Where(condition string) *QueryBuilder {
	q.conditions = append(q.conditions, condition)
	return q
}

// OrderBy sets the ORDER BY clause.
func (q *QueryBuilder) OrderBy(clause string) *QueryBuilder {
	q.orderBy = clause
	return q
}

// Limit caps the number of rows returned.
func (q *QueryBuilder) Limit(n int) *QueryBuilder {
	q.limit = n
	return q
}

// Build is the terminal method that assembles the final SQL string.
// It returns an error if From() was never called, because a SELECT without
// a table name is invalid SQL.
func (q *QueryBuilder) Build() (string, error) {
	if q.table == "" {
		return "", errors.New("query: From() must be called before Build()")
	}

	fields := "*"
	if len(q.fields) > 0 {
		fields = strings.Join(q.fields, ", ")
	}

	sql := fmt.Sprintf("SELECT %s FROM %s", fields, q.table)

	if len(q.conditions) > 0 {
		sql += " WHERE " + strings.Join(q.conditions, " AND ")
	}
	if q.orderBy != "" {
		sql += " ORDER BY " + q.orderBy
	}
	if q.limit > 0 {
		sql += fmt.Sprintf(" LIMIT %d", q.limit)
	}
	return sql, nil
}

func mustBuild(sql string, err error) string {
	if err != nil {
		return "ERROR: " + err.Error()
	}
	return sql
}

func main() {
	// All columns, no filters.
	fmt.Println(mustBuild(NewQuery().From("products").Build()))

	// Specific columns with two conditions, ordering, and a row cap.
	fmt.Println(mustBuild(NewQuery().
		From("orders").
		Select("id", "user_id", "total", "created_at").
		Where("status = 'pending'").
		Where("total > 100").
		OrderBy("created_at DESC").
		Limit(50).
		Build()))

	// Admin user lookup.
	fmt.Println(mustBuild(NewQuery().
		From("users").
		Select("id", "name", "email").
		Where("active = true").
		Where("role = 'admin'").
		OrderBy("name ASC").
		Build()))

	// Validation: Build() without From() returns an error instead of invalid SQL.
	fmt.Println(mustBuild(NewQuery().Select("id").Where("active = true").Build()))
}
