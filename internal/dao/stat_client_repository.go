package dao

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"

	"eggtart-backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const statClientTableName = "t_agent_daily_stats"
const statClientBatchSize = 50

type StatClientRepository interface {
	BatchSave(ctx context.Context, rows []map[string]any) (int64, error)
	SumDurationsByDepartmentAndCreatedRange(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64) ([]AgentDailyStatsDepartmentDurationRow, error)
	SumDurationsByUserAndCreatedRange(ctx context.Context, startDate, endDateExclusive string, departmentIDs, userIDs []int64) ([]AgentDailyStatsUserDurationRow, error)
}

type AgentDailyStatsDepartmentDurationRow struct {
	OperateDate        string `gorm:"column:operate_date"`
	DepartmentID       int64  `gorm:"column:department_id"`
	TotalLoginDuration int64  `gorm:"column:total_login_duration"`
	TotalCallDuration  int64  `gorm:"column:total_call_duration"`
	TotalIdleDuration  int64  `gorm:"column:total_idle_duration"`
	TotalBusyDuration  int64  `gorm:"column:total_busy_duration"`
}

type AgentDailyStatsUserDurationRow struct {
	OperateDate        string `gorm:"column:operate_date"`
	UserID             int64  `gorm:"column:user_id"`
	DepartmentID       int64  `gorm:"column:department_id"`
	TotalLoginDuration int64  `gorm:"column:total_login_duration"`
	TotalCallDuration  int64  `gorm:"column:total_call_duration"`
	TotalIdleDuration  int64  `gorm:"column:total_idle_duration"`
	TotalBusyDuration  int64  `gorm:"column:total_busy_duration"`
}

type statClientRepository struct {
	db           *gorm.DB
	columnsOnce  sync.Once
	columns      map[string]struct{}
	columnsErr   error
	userRepoOnce sync.Once
	userRepo     UserRepository
}

func NewStatClientRepository(db *gorm.DB) StatClientRepository {
	return &statClientRepository{db: db}
}

func (r *statClientRepository) BatchSave(ctx context.Context, rows []map[string]any) (int64, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	columns, err := r.loadColumnSet(ctx)
	if err != nil {
		return 0, err
	}

	if requiresUserEnrichment(columns) {
		userByCno, err := r.loadUsersByCnos(ctx, rows)
		if err != nil {
			return 0, err
		}
		if len(userByCno) > 0 {
			enrichRowsWithUsers(rows, userByCno, columns)
		}
	}

	now := time.Now()
	payload := make([]map[string]any, 0, len(rows))
	keyMapping := make(map[string]string, 128) //nolint:mnd
	for _, row := range rows {
		normalized := normalizeForTable(row, columns, keyMapping)
		if len(normalized) == 0 {
			continue
		}
		if _, ok := columns["created_at"]; ok {
			if _, exists := normalized["created_at"]; !exists {
				normalized["created_at"] = now
			}
		}
		if _, ok := columns["updated_at"]; ok {
			normalized["updated_at"] = now
		}
		payload = append(payload, normalized)
	}

	if len(payload) == 0 {
		return 0, fmt.Errorf("no compatible fields found for table %s", statClientTableName)
	}

	updateColumns := collectUpdateColumns(payload)
	conflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "date"}, {Name: "cno"}},
		DoNothing: len(updateColumns) == 0,
	}
	if len(updateColumns) > 0 {
		conflict.DoUpdates = clause.AssignmentColumns(updateColumns)
	}

	var affected int64
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := 0; i < len(payload); i += statClientBatchSize {
			end := i + statClientBatchSize
			if end > len(payload) {
				end = len(payload)
			}
			chunk := payload[i:end]

			result := tx.Table(statClientTableName).
				Clauses(conflict).
				Create(&chunk)
			if result.Error != nil {
				return result.Error
			}
			affected += result.RowsAffected
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return affected, nil
}

func (r *statClientRepository) SumDurationsByDepartmentAndCreatedRange(ctx context.Context, startDate, endDateExclusive string, departmentIDs []int64) ([]AgentDailyStatsDepartmentDurationRow, error) {
	columns, err := r.loadColumnSet(ctx)
	if err != nil {
		return nil, err
	}

	departmentCol := resolveColumn("department_id", columns)
	createdAtCol := resolveColumn("created_at", columns)
	dateCol := resolveColumn("date", columns)
	if departmentCol == "" || (createdAtCol == "" && dateCol == "") {
		return nil, fmt.Errorf("required columns missing in %s", statClientTableName)
	}

	loginDurationCol := resolveColumn("loginDuration", columns)
	totalDurationCol := resolveColumn("totalDuration", columns)
	idleDurationCol := resolveColumn("idleDuration", columns)
	busyDurationCol := resolveColumn("workPauseDuration", columns)

	sumExpr := func(col, alias string) string {
		if col == "" {
			return fmt.Sprintf("0 AS %s", alias)
		}
		return fmt.Sprintf("SUM(COALESCE(`%s`, 0)) AS %s", col, alias)
	}

	queryRows := func(useDateCol bool) ([]AgentDailyStatsDepartmentDurationRow, error) {
		var operateDateExpr string
		var groupDateExpr string
		query := r.db.WithContext(ctx).Table(statClientTableName)

		if useDateCol {
			if dateCol == "" {
				return nil, nil
			}
			groupDateExpr = fmt.Sprintf("DATE_FORMAT(`%s`, '%%Y-%%m-%%d')", dateCol)
			operateDateExpr = fmt.Sprintf("%s AS operate_date", groupDateExpr)
			query = query.Where(fmt.Sprintf("`%s` >= ? AND `%s` < ?", dateCol, dateCol), startDate, endDateExclusive)
		} else {
			if createdAtCol == "" {
				return nil, nil
			}
			groupDateExpr = fmt.Sprintf("DATE_FORMAT(`%s`, '%%Y-%%m-%%d')", createdAtCol)
			operateDateExpr = fmt.Sprintf("%s AS operate_date", groupDateExpr)
			query = query.Where(fmt.Sprintf("`%s` >= CONCAT(?, ' 00:00:00') AND `%s` < CONCAT(?, ' 00:00:00')", createdAtCol, createdAtCol), startDate, endDateExclusive)
		}

		selectSQL := fmt.Sprintf("%s, `%s` AS department_id, %s, %s, %s, %s",
			operateDateExpr,
			departmentCol,
			sumExpr(loginDurationCol, "total_login_duration"),
			sumExpr(totalDurationCol, "total_call_duration"),
			sumExpr(idleDurationCol, "total_idle_duration"),
			sumExpr(busyDurationCol, "total_busy_duration"),
		)

		query = query.Select(selectSQL)
		if len(departmentIDs) > 0 {
			query = query.Where(fmt.Sprintf("`%s` IN ?", departmentCol), departmentIDs)
		}

		rows := make([]AgentDailyStatsDepartmentDurationRow, 0)
		err := query.Group(fmt.Sprintf("%s, `%s`", groupDateExpr, departmentCol)).Order("operate_date ASC, department_id ASC").Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		return rows, nil
	}

	// Prefer business date granularity; fallback to created_at when business date has no matches.
	if dateCol != "" {
		rows, err := queryRows(true)
		if err != nil {
			return nil, err
		}
		if len(rows) > 0 || createdAtCol == "" {
			return rows, nil
		}
	}

	rows, err := queryRows(false)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *statClientRepository) SumDurationsByUserAndCreatedRange(ctx context.Context, startDate, endDateExclusive string, departmentIDs, userIDs []int64) ([]AgentDailyStatsUserDurationRow, error) {
	if len(userIDs) == 0 {
		return []AgentDailyStatsUserDurationRow{}, nil
	}

	columns, err := r.loadColumnSet(ctx)
	if err != nil {
		return nil, err
	}

	userIDCol := resolveColumn("user_id", columns)
	departmentCol := resolveColumn("department_id", columns)
	createdAtCol := resolveColumn("created_at", columns)
	dateCol := resolveColumn("date", columns)
	if userIDCol == "" || (createdAtCol == "" && dateCol == "") {
		return nil, fmt.Errorf("required columns missing in %s", statClientTableName)
	}

	loginDurationCol := resolveColumn("loginDuration", columns)
	totalDurationCol := resolveColumn("totalDuration", columns)
	idleDurationCol := resolveColumn("idleDuration", columns)
	busyDurationCol := resolveColumn("workPauseDuration", columns)

	sumExpr := func(col, alias string) string {
		if col == "" {
			return fmt.Sprintf("0 AS %s", alias)
		}
		return fmt.Sprintf("SUM(COALESCE(`%s`, 0)) AS %s", col, alias)
	}

	queryRows := func(useDateCol bool) ([]AgentDailyStatsUserDurationRow, error) {
		var operateDateExpr string
		var groupDateExpr string
		query := r.db.WithContext(ctx).Table(statClientTableName)

		if useDateCol {
			if dateCol == "" {
				return nil, nil
			}
			groupDateExpr = fmt.Sprintf("DATE_FORMAT(`%s`, '%%Y-%%m-%%d')", dateCol)
			operateDateExpr = fmt.Sprintf("%s AS operate_date", groupDateExpr)
			query = query.Where(fmt.Sprintf("`%s` >= ? AND `%s` < ?", dateCol, dateCol), startDate, endDateExclusive)
		} else {
			if createdAtCol == "" {
				return nil, nil
			}
			groupDateExpr = fmt.Sprintf("DATE_FORMAT(`%s`, '%%Y-%%m-%%d')", createdAtCol)
			operateDateExpr = fmt.Sprintf("%s AS operate_date", groupDateExpr)
			query = query.Where(fmt.Sprintf("`%s` >= CONCAT(?, ' 00:00:00') AND `%s` < CONCAT(?, ' 00:00:00')", createdAtCol, createdAtCol), startDate, endDateExclusive)
		}

		departmentSelect := "0 AS department_id"
		groupExpr := fmt.Sprintf("%s, `%s`", groupDateExpr, userIDCol)
		if departmentCol != "" {
			departmentSelect = fmt.Sprintf("MAX(`%s`) AS department_id", departmentCol)
			groupExpr = fmt.Sprintf("%s, `%s`, `%s`", groupDateExpr, userIDCol, departmentCol)
		}

		selectSQL := fmt.Sprintf("%s, `%s` AS user_id, %s, %s, %s, %s, %s",
			operateDateExpr,
			userIDCol,
			departmentSelect,
			sumExpr(loginDurationCol, "total_login_duration"),
			sumExpr(totalDurationCol, "total_call_duration"),
			sumExpr(idleDurationCol, "total_idle_duration"),
			sumExpr(busyDurationCol, "total_busy_duration"),
		)

		query = query.Select(selectSQL).Where(fmt.Sprintf("`%s` IN ?", userIDCol), userIDs)
		if len(departmentIDs) > 0 && departmentCol != "" {
			query = query.Where(fmt.Sprintf("`%s` IN ?", departmentCol), departmentIDs)
		}

		rows := make([]AgentDailyStatsUserDurationRow, 0)
		err = query.Group(groupExpr).Order("operate_date ASC, user_id ASC").Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		return rows, nil
	}

	rows, err := queryRows(true)
	if err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		return rows, nil
	}
	return queryRows(false)
}

func (r *statClientRepository) loadColumnSet(ctx context.Context) (map[string]struct{}, error) {
	r.columnsOnce.Do(func() {
		type colRow struct {
			ColumnName string `gorm:"column:COLUMN_NAME"`
		}
		var rows []colRow
		err := r.db.WithContext(ctx).Raw(
			"SELECT COLUMN_NAME FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ?",
			statClientTableName,
		).Scan(&rows).Error
		if err != nil {
			r.columnsErr = err
			return
		}
		set := make(map[string]struct{}, len(rows))
		for _, row := range rows {
			if row.ColumnName == "" {
				continue
			}
			set[row.ColumnName] = struct{}{}
		}
		r.columns = set
	})

	if r.columnsErr != nil {
		return nil, r.columnsErr
	}
	if len(r.columns) == 0 {
		return nil, fmt.Errorf("no columns found for table %s", statClientTableName)
	}
	return r.columns, nil
}

func (r *statClientRepository) getUserRepo() UserRepository {
	r.userRepoOnce.Do(func() {
		r.userRepo = NewUserRepository(r.db)
	})
	return r.userRepo
}

func (r *statClientRepository) loadUsersByCnos(ctx context.Context, rows []map[string]any) (map[string]model.User, error) {
	cnos := extractCnos(rows)
	if len(cnos) == 0 {
		return map[string]model.User{}, nil
	}

	users, err := r.getUserRepo().FindByCnos(ctx, cnos)
	if err != nil {
		return nil, err
	}

	userByCno := make(map[string]model.User, len(users))
	for _, u := range users {
		cno := fmt.Sprintf("%04d", u.ID)
		userByCno[cno] = u
	}
	return userByCno, nil
}

func extractCnos(rows []map[string]any) []string {
	seen := make(map[string]struct{}, len(rows))
	cnos := make([]string, 0, len(rows))
	for _, row := range rows {
		cno := strings.TrimSpace(fmt.Sprint(row["cno"]))
		if cno == "" || cno == "<nil>" {
			continue
		}
		if _, ok := seen[cno]; ok {
			continue
		}
		seen[cno] = struct{}{}
		cnos = append(cnos, cno)
	}
	return cnos
}

func requiresUserEnrichment(columns map[string]struct{}) bool {
	_, hasUserID := columns["user_id"]
	_, hasUsername := columns["username"]
	_, hasNickname := columns["nickname"]
	_, hasEmail := columns["email"]
	_, hasPhone := columns["phone"]
	_, hasDepartmentID := columns["department_id"]
	return hasUserID || hasUsername || hasNickname || hasEmail || hasPhone || hasDepartmentID
}

func enrichRowsWithUsers(rows []map[string]any, userByCno map[string]model.User, columns map[string]struct{}) {
	for _, row := range rows {
		cno := strings.TrimSpace(fmt.Sprint(row["cno"]))
		if cno == "" || cno == "<nil>" {
			continue
		}
		user, ok := userByCno[cno]
		if !ok {
			continue
		}
		if _, has := columns["user_id"]; has {
			row["user_id"] = user.ID
		}
		if _, has := columns["username"]; has {
			row["username"] = user.Username
		}
		if _, has := columns["nickname"]; has {
			row["nickname"] = user.Nickname
		}
		if _, has := columns["email"]; has {
			row["email"] = user.Email
		}
		if _, has := columns["phone"]; has {
			row["phone"] = user.Phone
		}
		if _, has := columns["department_id"]; has {
			row["department_id"] = user.DepartmentID
		}
	}
}

func collectUpdateColumns(payload []map[string]any) []string {
	set := map[string]struct{}{}
	for _, row := range payload {
		for k := range row {
			if k == "id" || k == "date" || k == "cno" || k == "created_at" {
				continue
			}
			set[k] = struct{}{}
		}
	}

	columns := make([]string, 0, len(set))
	for k := range set {
		columns = append(columns, k)
	}
	return columns
}

func normalizeForTable(row map[string]any, columns map[string]struct{}, keyMapping map[string]string) map[string]any {
	if len(row) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(row))
	for k, v := range row {
		if mapped, ok := keyMapping[k]; ok {
			if mapped != "" {
				out[mapped] = v
			}
			continue
		}

		mapped := resolveColumn(k, columns)
		keyMapping[k] = mapped
		if mapped != "" {
			out[mapped] = v
		}
	}
	return out
}

func resolveColumn(key string, columns map[string]struct{}) string {
	candidates := []string{key, toSnakeCase(key), strings.ToLower(key)}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if _, ok := columns[candidate]; ok {
			return candidate
		}
	}
	return ""
}

func toSnakeCase(in string) string {
	if in == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(in) + 4) //nolint:mnd
	for i, r := range in {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
