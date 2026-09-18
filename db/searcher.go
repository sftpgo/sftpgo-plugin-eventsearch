// Copyright (C) 2021-2026 Nicola Murino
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
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/sftpgo/sdk/plugin/eventsearcher"

	"github.com/sftpgo/sftpgo-plugin-eventsearch/logger"
)

var (
	errNoLimit = errors.New("please specify a limit")
)

type Searcher struct{}

func (s *Searcher) SearchFsEvents(filters *eventsearcher.FsEventSearch) ([]byte, error) {
	if filters.Limit <= 0 {
		return nil, errNoLimit
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultQueryTimeout)
	defer cancel()

	qb := newQueryBuilder(
		buildSelectClause(fsEventSelectColumns),
		"FROM eventstore_fs_events",
	)

	if filters.StartTimestamp > 0 {
		qb.addWhere(quoteColumn("timestamp")+" >= ?", filters.StartTimestamp)
	}
	if filters.EndTimestamp > 0 {
		qb.addWhere(quoteColumn("timestamp")+" <= ?", filters.EndTimestamp)
	}
	if len(filters.Actions) > 0 {
		qb.addWhereIn("action", toAnySlice(filters.Actions))
	}
	if filters.Username != "" {
		qb.addWhere("username = ?", filters.Username)
	}
	if filters.IP != "" {
		qb.addWhere("ip = ?", filters.IP)
	}
	if filters.SSHCmd != "" {
		qb.addWhere("ssh_cmd = ?", filters.SSHCmd)
	}
	if len(filters.Protocols) > 0 {
		qb.addWhereIn("protocol", toAnySlice(filters.Protocols))
	}
	if len(filters.InstanceIDs) > 0 {
		qb.addWhereIn("instance_id", toAnySlice(filters.InstanceIDs))
	}
	if len(filters.Statuses) > 0 {
		qb.addWhereIn("status", toAnySliceInt32(filters.Statuses))
	}
	if filters.FsProvider >= 0 {
		qb.addWhere("fs_provider = ?", filters.FsProvider)
	}
	if filters.Bucket != "" {
		qb.addWhere("bucket = ?", filters.Bucket)
	}
	if filters.Endpoint != "" {
		qb.addWhere("endpoint = ?", filters.Endpoint)
	}
	if filters.Role != "" {
		qb.addWhere("role = ?", filters.Role)
	}

	qb.limit = filters.Limit

	if filters.Order == 0 {
		if filters.FromID != "" {
			qb.addCompositeCursor("eventstore_fs_events", filters.FromID, true)
		}
		qb.orderBy = quoteColumn("timestamp") + " DESC, id DESC"
	} else {
		if filters.FromID != "" {
			qb.addCompositeCursor("eventstore_fs_events", filters.FromID, false)
		}
		qb.orderBy = quoteColumn("timestamp") + " ASC, id ASC"
	}

	query, args := qb.build()
	rows, err := dbHandle.QueryContext(ctx, query, args...)
	if err != nil {
		logger.AppLogger.Warn("unable to search fs events", "error", err)
		return nil, err
	}
	defer rows.Close()

	results := make([]FsEvent, 0)
	for rows.Next() {
		ev, err := scanFsEvent(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return json.Marshal(results)
}

func (s *Searcher) SearchProviderEvents(filters *eventsearcher.ProviderEventSearch) ([]byte, error) {
	if filters.Limit <= 0 {
		return nil, errNoLimit
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultQueryTimeout)
	defer cancel()

	columns := providerEventSelectColumns
	if filters.OmitObjectData {
		columns = providerEventSelectColumnsNoData
	}

	qb := newQueryBuilder(
		buildSelectClause(columns),
		"FROM eventstore_provider_events",
	)

	if filters.StartTimestamp > 0 {
		qb.addWhere(quoteColumn("timestamp")+" >= ?", filters.StartTimestamp)
	}
	if filters.EndTimestamp > 0 {
		qb.addWhere(quoteColumn("timestamp")+" <= ?", filters.EndTimestamp)
	}
	if len(filters.Actions) > 0 {
		qb.addWhereIn("action", toAnySlice(filters.Actions))
	}
	if filters.Username != "" {
		qb.addWhere("username = ?", filters.Username)
	}
	if filters.IP != "" {
		qb.addWhere("ip = ?", filters.IP)
	}
	if len(filters.ObjectTypes) > 0 {
		qb.addWhereIn("object_type", toAnySlice(filters.ObjectTypes))
	}
	if filters.ObjectName != "" {
		qb.addWhere("object_name = ?", filters.ObjectName)
	}
	if len(filters.InstanceIDs) > 0 {
		qb.addWhereIn("instance_id", toAnySlice(filters.InstanceIDs))
	}
	if filters.Role != "" {
		qb.addWhere("role = ?", filters.Role)
	}

	qb.limit = filters.Limit

	if filters.Order == 0 {
		if filters.FromID != "" {
			qb.addCompositeCursor("eventstore_provider_events", filters.FromID, true)
		}
		qb.orderBy = quoteColumn("timestamp") + " DESC, id DESC"
	} else {
		if filters.FromID != "" {
			qb.addCompositeCursor("eventstore_provider_events", filters.FromID, false)
		}
		qb.orderBy = quoteColumn("timestamp") + " ASC, id ASC"
	}

	query, args := qb.build()
	rows, err := dbHandle.QueryContext(ctx, query, args...)
	if err != nil {
		logger.AppLogger.Warn("unable to search provider events", "error", err)
		return nil, err
	}
	defer rows.Close()

	results := make([]ProviderEvent, 0)
	for rows.Next() {
		ev, err := scanProviderEvent(rows, filters.OmitObjectData)
		if err != nil {
			return nil, err
		}
		results = append(results, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return json.Marshal(results)
}

func (s *Searcher) SearchLogEvents(filters *eventsearcher.LogEventSearch) ([]byte, error) {
	if filters.Limit <= 0 {
		return nil, errNoLimit
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultQueryTimeout)
	defer cancel()

	qb := newQueryBuilder(
		buildSelectClause(logEventSelectColumns),
		"FROM eventstore_log_events",
	)

	if filters.StartTimestamp > 0 {
		qb.addWhere(quoteColumn("timestamp")+" >= ?", filters.StartTimestamp)
	}
	if filters.EndTimestamp > 0 {
		qb.addWhere(quoteColumn("timestamp")+" <= ?", filters.EndTimestamp)
	}
	if len(filters.Events) > 0 {
		qb.addWhereIn("event", toAnySliceInt32(filters.Events))
	}
	if len(filters.Protocols) > 0 {
		qb.addWhereIn("protocol", toAnySlice(filters.Protocols))
	}
	if filters.Username != "" {
		qb.addWhere("username = ?", filters.Username)
	}
	if filters.IP != "" {
		qb.addWhere("ip = ?", filters.IP)
	}
	if len(filters.InstanceIDs) > 0 {
		qb.addWhereIn("instance_id", toAnySlice(filters.InstanceIDs))
	}
	if filters.Role != "" {
		qb.addWhere("role = ?", filters.Role)
	}

	qb.limit = filters.Limit

	if filters.Order == 0 {
		if filters.FromID != "" {
			qb.addCompositeCursor("eventstore_log_events", filters.FromID, true)
		}
		qb.orderBy = quoteColumn("timestamp") + " DESC, id DESC"
	} else {
		if filters.FromID != "" {
			qb.addCompositeCursor("eventstore_log_events", filters.FromID, false)
		}
		qb.orderBy = quoteColumn("timestamp") + " ASC, id ASC"
	}

	query, args := qb.build()
	rows, err := dbHandle.QueryContext(ctx, query, args...)
	if err != nil {
		logger.AppLogger.Warn("unable to search log events", "error", err)
		return nil, err
	}
	defer rows.Close()

	results := make([]LogEvent, 0)
	for rows.Next() {
		ev, err := scanLogEvent(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return json.Marshal(results)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanFsEvent(row rowScanner) (FsEvent, error) {
	var ev FsEvent
	var fsPath, fsTargetPath, virtualPath, virtualTargetPath sql.NullString
	var sshCmd, ip, sessionID, bucket, endpoint, role, instanceID sql.NullString
	var fileSize, elapsed sql.NullInt64
	var status, fsProvider, openFlags sql.NullInt32

	err := row.Scan(
		&ev.ID, &ev.Timestamp, &ev.Action, &ev.Username,
		&fsPath, &fsTargetPath, &virtualPath, &virtualTargetPath,
		&sshCmd, &fileSize, &elapsed, &status,
		&ev.Protocol, &ip, &sessionID, &fsProvider,
		&bucket, &endpoint, &openFlags, &role, &instanceID,
	)
	if err != nil {
		return ev, err
	}
	ev.FsPath = fsPath.String
	ev.FsTargetPath = fsTargetPath.String
	ev.VirtualPath = virtualPath.String
	ev.VirtualTargetPath = virtualTargetPath.String
	ev.SSHCmd = sshCmd.String
	ev.FileSize = fileSize.Int64
	ev.Elapsed = elapsed.Int64
	ev.Status = int(status.Int32)
	ev.IP = ip.String
	ev.SessionID = sessionID.String
	ev.FsProvider = int(fsProvider.Int32)
	ev.Bucket = bucket.String
	ev.Endpoint = endpoint.String
	ev.OpenFlags = int(openFlags.Int32)
	ev.Role = role.String
	ev.InstanceID = instanceID.String
	return ev, nil
}

func scanProviderEvent(row rowScanner, omitObjectData bool) (ProviderEvent, error) {
	var ev ProviderEvent
	var ip, objectType, objectName, role, instanceID sql.NullString

	if omitObjectData {
		err := row.Scan(
			&ev.ID, &ev.Timestamp, &ev.Action, &ev.Username,
			&ip, &objectType, &objectName,
			&role, &instanceID,
		)
		if err != nil {
			return ev, err
		}
	} else {
		var objectData []byte
		err := row.Scan(
			&ev.ID, &ev.Timestamp, &ev.Action, &ev.Username,
			&ip, &objectType, &objectName, &objectData,
			&role, &instanceID,
		)
		if err != nil {
			return ev, err
		}
		ev.ObjectData = objectData
	}
	ev.IP = ip.String
	ev.ObjectType = objectType.String
	ev.ObjectName = objectName.String
	ev.Role = role.String
	ev.InstanceID = instanceID.String
	return ev, nil
}

func scanLogEvent(row rowScanner) (LogEvent, error) {
	var ev LogEvent
	var protocol, username, ip, message, role, instanceID sql.NullString

	err := row.Scan(
		&ev.ID, &ev.Timestamp, &ev.Event, &protocol,
		&username, &ip, &message, &role, &instanceID,
	)
	if err != nil {
		return ev, err
	}
	ev.Protocol = protocol.String
	ev.Username = username.String
	ev.IP = ip.String
	ev.Message = message.String
	ev.Role = role.String
	ev.InstanceID = instanceID.String
	return ev, nil
}

func toAnySlice[T any](s []T) []any {
	result := make([]any, len(s))
	for i, v := range s {
		result[i] = v
	}
	return result
}

func toAnySliceInt32(s []int32) []any {
	result := make([]any, len(s))
	for i, v := range s {
		result[i] = v
	}
	return result
}
