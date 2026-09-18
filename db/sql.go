// Copyright (C) 2026 Nicola Murino
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, version 3.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package db

import (
	"fmt"
	"strings"
)

type queryBuilder struct {
	selectClause string
	fromClause   string
	wheres       []string
	args         []any
	orderBy      string
	limit        int
}

func newQueryBuilder(selectClause, fromClause string) *queryBuilder {
	return &queryBuilder{
		selectClause: selectClause,
		fromClause:   fromClause,
	}
}

func (qb *queryBuilder) addWhere(condition string, arg any) {
	qb.wheres = append(qb.wheres, condition)
	qb.args = append(qb.args, arg)
}

func (qb *queryBuilder) addWhereIn(column string, values []any) {
	if len(values) == 0 {
		return
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(values)), ",")
	qb.wheres = append(qb.wheres, fmt.Sprintf("%s IN (%s)", quoteColumn(column), placeholders))
	qb.args = append(qb.args, values...)
}

func (qb *queryBuilder) addCompositeCursor(table, fromID string, descending bool) {
	tsCol := quoteColumn("timestamp")
	if descending {
		tsSubquery := fmt.Sprintf("(SELECT %s FROM %s WHERE id = ?)", tsCol, table)
		qb.wheres = append(qb.wheres, fmt.Sprintf("(%s, id) < (%s, ?)", tsCol, tsSubquery))
	} else {
		tsSubquery := fmt.Sprintf("COALESCE((SELECT %s FROM %s WHERE id = ?), 0)", tsCol, table)
		qb.wheres = append(qb.wheres, fmt.Sprintf("(%s, id) > (%s, ?)", tsCol, tsSubquery))
	}
	qb.args = append(qb.args, fromID, fromID)
}

func (qb *queryBuilder) build() (string, []any) {
	var sb strings.Builder
	sb.WriteString(qb.selectClause)
	sb.WriteString(" ")
	sb.WriteString(qb.fromClause)
	if len(qb.wheres) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(qb.wheres, " AND "))
	}
	if qb.orderBy != "" {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(qb.orderBy)
	}
	if qb.limit > 0 {
		fmt.Fprintf(&sb, " LIMIT %d", qb.limit)
	}

	query := sb.String()
	if driverName == driverNamePostgreSQL {
		query = convertToPositionalParams(query)
	}
	return query, qb.args
}

func convertToPositionalParams(query string) string {
	var sb strings.Builder
	paramIdx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&sb, "$%d", paramIdx)
			paramIdx++
		} else {
			sb.WriteByte(query[i])
		}
	}
	return sb.String()
}

func quoteColumn(col string) string {
	switch driverName {
	case driverNameMySQL:
		return "`" + col + "`"
	default:
		return `"` + col + `"`
	}
}

var (
	fsEventSelectColumns = []string{
		"id", "timestamp", "action", "username",
		"fs_path", "fs_target_path", "virtual_path", "virtual_target_path",
		"ssh_cmd", "file_size", "elapsed", "status",
		"protocol", "ip", "session_id", "fs_provider",
		"bucket", "endpoint", "open_flags", "role", "instance_id",
	}
	providerEventSelectColumns = []string{
		"id", "timestamp", "action", "username",
		"ip", "object_type", "object_name", "object_data",
		"role", "instance_id",
	}
	providerEventSelectColumnsNoData = []string{
		"id", "timestamp", "action", "username",
		"ip", "object_type", "object_name",
		"role", "instance_id",
	}
	logEventSelectColumns = []string{
		"id", "timestamp", "event", "protocol",
		"username", "ip", "message", "role", "instance_id",
	}
)

func quoteColumns(columns []string) string {
	quoted := make([]string, len(columns))
	for i, c := range columns {
		quoted[i] = quoteColumn(c)
	}
	return strings.Join(quoted, ",")
}

func buildSelectClause(columns []string) string {
	return "SELECT " + quoteColumns(columns)
}
