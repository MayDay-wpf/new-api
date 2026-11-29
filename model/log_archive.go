package model

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

const (
	// LogArchiveTablePrefix prefixes every monthly history-log archive table.
	// The full name is logs_archive_YYYYMM; the name is always derived from a
	// validated month, never from raw request input.
	LogArchiveTablePrefix = "logs_archive_"
	logArchiveMonthLayout = "200601"
)

var logArchiveTablePattern = regexp.MustCompile(`^` + LogArchiveTablePrefix + `(\d{6})$`)

// logArchiveColumns is the explicit column list copied from logs into an
// archive table. It is kept explicit so that a column added to logs later
// cannot break inserts into an archive table created by an older version.
var logArchiveColumns = []string{
	"id",
	"user_id",
	"created_at",
	"type",
	"content",
	"username",
	"token_name",
	"model_name",
	"quota",
	"prompt_tokens",
	"completion_tokens",
	"use_time",
	"is_stream",
	"channel_id",
	"channel_name",
	"token_id",
	"group",
	"ip",
	"request_id",
	"upstream_request_id",
	"other",
}

// LogArchiveMonth describes one monthly archive table and its row count.
type LogArchiveMonth struct {
	Month   string `json:"month"`
	Table   string `json:"table"`
	Count   int64  `json:"count"`
	StartAt int64  `json:"start_at"`
	EndAt   int64  `json:"end_at"`
}

// LogArchiveMonthOf returns the UTC month key (YYYYMM) of a Unix timestamp.
// UTC keeps the monthly split identical across nodes in different time zones.
func LogArchiveMonthOf(timestamp int64) string {
	return time.Unix(timestamp, 0).UTC().Format(logArchiveMonthLayout)
}

// LogArchiveMonthRange returns the [start, end) Unix range of an archive month.
func LogArchiveMonthRange(month string) (int64, int64, bool) {
	normalized, ok := normalizeLogArchiveMonth(month)
	if !ok {
		return 0, 0, false
	}
	start, err := time.ParseInLocation(logArchiveMonthLayout, normalized, time.UTC)
	if err != nil {
		return 0, 0, false
	}
	return start.Unix(), start.AddDate(0, 1, 0).Unix(), true
}

// normalizeLogArchiveMonth accepts YYYYMM and YYYY-MM and returns YYYYMM.
func normalizeLogArchiveMonth(value string) (string, bool) {
	month := strings.ReplaceAll(strings.TrimSpace(value), "-", "")
	if len(month) != 6 {
		return "", false
	}
	if _, err := time.ParseInLocation(logArchiveMonthLayout, month, time.UTC); err != nil {
		return "", false
	}
	return month, true
}

func logArchiveTableName(month string) string {
	return LogArchiveTablePrefix + month
}

// logArchiveQuote quotes identifiers for the active log database dialect.
func logArchiveQuote(value string) string {
	if common.UsingLogDatabase(common.DatabaseTypeMySQL) || common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		return "`" + value + "`"
	}
	return `"` + value + `"`
}

// ensureLogArchiveTable creates the monthly archive table if missing. The
// table mirrors the live logs schema; existing tables are left untouched.
func ensureLogArchiveTable(table string) error {
	switch common.LogDatabaseType() {
	case common.DatabaseTypeMySQL:
		return LOG_DB.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s` LIKE `logs`", table)).Error
	case common.DatabaseTypePostgreSQL:
		if err := LOG_DB.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS "%s" AS SELECT * FROM logs WITH NO DATA`, table)).Error; err != nil {
			return err
		}
		return ensureLogArchiveIndex(table)
	case common.DatabaseTypeClickHouse:
		return LOG_DB.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s` AS logs", table)).Error
	default:
		if err := LOG_DB.Exec(fmt.Sprintf(`CREATE TABLE IF NOT EXISTS "%s" AS SELECT * FROM logs WHERE 1 = 0`, table)).Error; err != nil {
			return err
		}
		return ensureLogArchiveIndex(table)
	}
}

// ensureLogArchiveIndex gives the read-only archive table its own created_at
// index. MySQL already copies the logs indexes through CREATE TABLE LIKE, and
// ClickHouse copies the ORDER BY key through CREATE TABLE AS.
func ensureLogArchiveIndex(table string) error {
	index := table + "_created_at_id_idx"
	return LOG_DB.Exec(fmt.Sprintf(`CREATE INDEX IF NOT EXISTS "%s" ON "%s" (created_at, id)`, index, table)).Error
}

// ArchiveOldLogBatch moves one batch of logs older than targetTimestamp into
// their monthly archive tables. The insert and the source delete run in one
// transaction, so a crash can never leave a row both archived and live; rows
// already present in the archive are replaced first, which makes a retried
// batch idempotent.
func ArchiveOldLogBatch(ctx context.Context, targetTimestamp int64, limit int) (int64, error) {
	if limit <= 0 {
		limit = 100
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	// ClickHouse has no transactions and per-row mutations are very expensive,
	// so it archives whole months in one synchronous pass (mirroring the old
	// single-mutation delete path).
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		return archiveOldLogsClickHouse(ctx, targetTimestamp)
	}

	type logRef struct {
		Id        int
		CreatedAt int64
	}
	var refs []logRef
	if err := LOG_DB.WithContext(ctx).Model(&Log{}).
		Select("id", "created_at").
		Where("created_at < ?", targetTimestamp).
		Order("created_at asc, id asc").
		Limit(limit).
		Find(&refs).Error; err != nil {
		return 0, err
	}
	if len(refs) == 0 {
		return 0, nil
	}

	groups := make(map[string][]int)
	for _, ref := range refs {
		month := LogArchiveMonthOf(ref.CreatedAt)
		groups[month] = append(groups[month], ref.Id)
	}
	months := make([]string, 0, len(groups))
	for month := range groups {
		months = append(months, month)
	}
	sort.Strings(months)

	var archived int64
	for _, month := range months {
		if err := archiveLogIDs(ctx, logArchiveTableName(month), groups[month]); err != nil {
			return archived, err
		}
		archived += int64(len(groups[month]))
	}
	return archived, nil
}

func archiveLogIDs(ctx context.Context, table string, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	if err := ensureLogArchiveTable(table); err != nil {
		return err
	}

	columns := make([]string, 0, len(logArchiveColumns))
	for _, column := range logArchiveColumns {
		columns = append(columns, logArchiveQuote(column))
	}
	columnList := strings.Join(columns, ", ")
	archive := logArchiveQuote(table)
	source := logArchiveQuote("logs")
	idColumn := logArchiveQuote("id")

	return LOG_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Replace any partially archived copy first so retries stay idempotent.
		if err := tx.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s IN ?", archive, idColumn), ids).Error; err != nil {
			return err
		}
		if err := tx.Exec(fmt.Sprintf("INSERT INTO %s (%s) SELECT %s FROM %s WHERE %s IN ?", archive, columnList, columnList, source, idColumn), ids).Error; err != nil {
			return err
		}
		return tx.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s IN ?", source, idColumn), ids).Error
	})
}

func archiveOldLogsClickHouse(ctx context.Context, targetTimestamp int64) (int64, error) {
	var rows []struct {
		Month string
	}
	if err := LOG_DB.WithContext(ctx).Raw(
		"SELECT toString(toYYYYMM(toDateTime(created_at, 'UTC'))) AS month FROM logs WHERE created_at < ? GROUP BY month ORDER BY month",
		targetTimestamp,
	).Scan(&rows).Error; err != nil {
		return 0, err
	}

	var archived int64
	for _, row := range rows {
		start, end, ok := LogArchiveMonthRange(row.Month)
		if !ok {
			continue
		}
		var count int64
		if err := LOG_DB.WithContext(ctx).Table("logs").
			Where("created_at >= ? AND created_at < ? AND created_at < ?", start, end, targetTimestamp).
			Count(&count).Error; err != nil {
			return archived, err
		}
		if count == 0 {
			continue
		}

		table := logArchiveTableName(row.Month)
		if err := ensureLogArchiveTable(table); err != nil {
			return archived, err
		}
		insert := fmt.Sprintf(
			"INSERT INTO `%s` SELECT * FROM logs WHERE created_at >= ? AND created_at < ? AND created_at < ?",
			table,
		)
		if err := LOG_DB.WithContext(ctx).Exec(insert, start, end, targetTimestamp).Error; err != nil {
			return archived, err
		}
		if err := LOG_DB.WithContext(ctx).Exec(
			"ALTER TABLE logs DELETE WHERE created_at >= ? AND created_at < ? AND created_at < ? SETTINGS mutations_sync = 1",
			start, end, targetTimestamp,
		).Error; err != nil {
			return archived, err
		}
		archived += count
	}
	return archived, nil
}

// ListLogArchiveMonths lists every monthly archive table, newest first.
func ListLogArchiveMonths() ([]LogArchiveMonth, error) {
	tables, err := listLogArchiveTables()
	if err != nil {
		return nil, err
	}

	months := make([]LogArchiveMonth, 0, len(tables))
	for _, table := range tables {
		matches := logArchiveTablePattern.FindStringSubmatch(table)
		if len(matches) != 2 {
			continue
		}
		month := matches[1]
		start, end, ok := LogArchiveMonthRange(month)
		if !ok {
			continue
		}
		var count int64
		if err := LOG_DB.Table(table).Count(&count).Error; err != nil {
			return nil, err
		}
		months = append(months, LogArchiveMonth{
			Month:   month,
			Table:   table,
			Count:   count,
			StartAt: start,
			EndAt:   end,
		})
	}

	sort.Slice(months, func(i, j int) bool {
		return months[i].Month > months[j].Month
	})
	return months, nil
}

func listLogArchiveTables() ([]string, error) {
	type tableRow struct {
		Name string `gorm:"column:name"`
	}
	type mysqlTableRow struct {
		Name string `gorm:"column:table_name"`
	}

	pattern := LogArchiveTablePrefix + "%"
	switch common.LogDatabaseType() {
	case common.DatabaseTypeMySQL:
		var rows []mysqlTableRow
		err := LOG_DB.Raw(
			"SELECT table_name AS table_name FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name LIKE ?",
			pattern,
		).Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		return tableRowNames(rows, func(row mysqlTableRow) string { return row.Name }), nil
	case common.DatabaseTypePostgreSQL:
		var rows []mysqlTableRow
		err := LOG_DB.Raw(
			"SELECT table_name AS table_name FROM information_schema.tables WHERE table_schema = current_schema() AND table_name LIKE ?",
			pattern,
		).Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		return tableRowNames(rows, func(row mysqlTableRow) string { return row.Name }), nil
	case common.DatabaseTypeClickHouse:
		var rows []tableRow
		err := LOG_DB.Raw(
			"SELECT name FROM system.tables WHERE database = currentDatabase() AND name LIKE ?",
			pattern,
		).Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		return tableRowNames(rows, func(row tableRow) string { return row.Name }), nil
	default:
		var rows []tableRow
		err := LOG_DB.Raw(
			"SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE ?",
			pattern,
		).Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		return tableRowNames(rows, func(row tableRow) string { return row.Name }), nil
	}
}

func tableRowNames[T any](rows []T, name func(T) string) []string {
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, name(row))
	}
	return names
}

// GetLogArchiveLogs queries one monthly archive table with the shared log
// filters. month accepts YYYYMM or YYYY-MM.
func GetLogArchiveLogs(month string, filter LogFilter, startIdx int, num int) (logs []*Log, total int64, err error) {
	normalized, ok := normalizeLogArchiveMonth(month)
	if !ok {
		return nil, 0, common.NewMessage("Invalid archive month")
	}
	table := logArchiveTableName(normalized)

	tx, err := filter.applyToTable(LOG_DB, table)
	if err != nil {
		return nil, 0, err
	}
	if err = tx.Table(table).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := table + ".created_at desc, " + table + ".id desc"
	if common.UsingLogDatabase(common.DatabaseTypeClickHouse) {
		order = clickHouseLogOrder(table + ".")
	}
	if err = tx.Table(table).Order(order).Limit(num).Offset(startIdx).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	if err = fillLogChannelNames(logs); err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// LogArchiveStats summarizes one archive table under the active filters.
type LogArchiveStats struct {
	Quota  int64 `json:"quota"`
	Count  int64 `json:"count"`
	Tokens int64 `json:"tokens"`
}

// GetLogArchiveStats aggregates quota and tokens for one monthly archive table
// with the same filters as the archive list.
func GetLogArchiveStats(month string, filter LogFilter) (LogArchiveStats, error) {
	normalized, ok := normalizeLogArchiveMonth(month)
	if !ok {
		return LogArchiveStats{}, common.NewMessage("Invalid archive month")
	}
	table := logArchiveTableName(normalized)

	tx, err := filter.applyToTable(LOG_DB, table)
	if err != nil {
		return LogArchiveStats{}, err
	}
	stats := LogArchiveStats{}
	err = tx.Table(table).
		Select(
			"COALESCE(sum(quota), 0) AS quota, count(*) AS count, COALESCE(sum(prompt_tokens), 0) + COALESCE(sum(completion_tokens), 0) AS tokens",
		).
		Scan(&stats).Error
	return stats, err
}

// StreamLogArchiveLogs streams every archived log matching filter, newest
// first, shaped like the administrator log export.
func StreamLogArchiveLogs(ctx context.Context, month string, filter LogFilter, role int, fn func(*Log) error) error {
	normalized, ok := normalizeLogArchiveMonth(month)
	if !ok {
		return common.NewMessage("Invalid archive month")
	}
	table := logArchiveTableName(normalized)

	tx, err := filter.applyToTable(LOG_DB.WithContext(ctx), table)
	if err != nil {
		return err
	}
	visibility := logOtherVisibilityAdmin
	if role >= common.RoleRootUser {
		visibility = logOtherVisibilityRoot
	}
	channelNames := make(map[int]string)
	return streamLogRows(tx, table, table+".created_at desc, "+table+".id desc", func(log *Log) error {
		if log.ChannelId != 0 {
			name, ok := channelNames[log.ChannelId]
			if !ok {
				if channel, err := CacheGetChannel(log.ChannelId); err == nil {
					name = channel.Name
				}
				channelNames[log.ChannelId] = name
			}
			log.ChannelName = name
		}
		log.Other = formatLogOtherJSON(log.Other, visibility)
		return fn(log)
	})
}
