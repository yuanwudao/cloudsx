package models

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	// LogDefaultLimit 日志默认分页大小
	LogDefaultLimit = 15
	// LogExportMaxRecords 导出CSV最大记录数
	LogExportMaxRecords = 50000
	// LogArchiveBatchSize 归档批次大小
	LogArchiveBatchSize = 10000
	// LogDefaultRetention 默认日志保留天数
	LogDefaultRetention = 90
	// LogStatsDateMaxDays 统计按日期最多返回天数
	LogStatsDateMaxDays = 60
)

// LogAdmin 管理员日志
type LogAdmin struct {
	ID         uint      `gorm:"primaryKey;autoIncrement;type:integer" json:"id"`
	Uid        uint      `gorm:"type:int(11);default:0" json:"uid"`
	Content    string    `gorm:"type:text;default:''" json:"content"`
	ActionType string    `gorm:"type:varchar(50);default:''" json:"action_type"`
	IP         string    `gorm:"type:varchar(45);default:''" json:"ip"`
	CreatedAt  time.Time `json:"created_at"`
}

// LogAdminItem 日志列表项
type LogAdminItem struct {
	ID         uint   `json:"id"`
	Uid        uint   `json:"uid"`
	Username   string `json:"username"`
	Content    string `json:"content"`
	ActionType string `json:"action_type"`
	IP         string `json:"ip"`
	CreatedAt  string `json:"created_at"`
}

// LogAdminListResult 查询列表结果
type LogAdminListResult struct {
	Total int            `json:"total"`
	List  []LogAdminItem `json:"list"`
}

// CreateLogAdmin 创建日志
func CreateLogAdmin(tx *gorm.DB, uid uint, content string) error {
	return CreateLogAdminWithType(tx, uid, content, "", "")
}

// CreateLogAdminWithType 创建日志（带操作类型）
func CreateLogAdminWithType(tx *gorm.DB, uid uint, content, actionType, ip string) error {
	if uid == 0 {
		return errors.New("uid是必传参数")
	}

	if content == "" {
		return errors.New("content是必传参数")
	}

	entry := LogAdmin{
		Uid:        uid,
		Content:    content,
		ActionType: actionType,
		IP:         ip,
		CreatedAt:  time.Now(),
	}

	return tx.Create(&entry).Error
}

// BuildAdminLogQuery 构建管理员日志的筛选查询
func BuildAdminLogQuery(tx *gorm.DB, uid int, content, actionType string, startTime, endTime time.Time) *gorm.DB {
	query := tx.Model(&LogAdmin{})
	if uid > 0 {
		query = query.Where("uid = ?", uid)
	}
	if content != "" {
		escaped := strings.ReplaceAll(content, "%", "\\%")
		escaped = strings.ReplaceAll(escaped, "_", "\\_")
		query = query.Where("content LIKE ?", "%"+escaped+"%")
	}
	if actionType != "" {
		query = query.Where("action_type = ?", actionType)
	}
	if !startTime.IsZero() {
		query = query.Where("created_at >= ?", startTime)
	}
	if !endTime.IsZero() {
		query = query.Where("created_at <= ?", endTime)
	}
	return query
}

// GetLogAdminList 查询日志列表
func GetLogAdminList(tx *gorm.DB, offset, limit, uid int, content, actionType string, startTime, endTime time.Time) (*LogAdminListResult, error) {
	if offset < 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = LogDefaultLimit
	}

	query := BuildAdminLogQuery(tx, uid, content, actionType, startTime, endTime)

	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}

	var logs []LogAdmin
	if err := query.Session(&gorm.Session{}).Offset(offset).Limit(limit).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, err
	}

	userIDMap := make(map[uint]string)
	var users []struct {
		ID   uint   `gorm:"column:id"`
		Name string `gorm:"column:name"`
	}

	userIDs := make([]uint, 0)
	idSet := make(map[uint]struct{})
	for _, log := range logs {
		if _, exists := idSet[log.Uid]; !exists {
			idSet[log.Uid] = struct{}{}
			userIDs = append(userIDs, log.Uid)
		}
	}

	if len(userIDs) > 0 {
		if err := tx.Table("users").
			Select("id, name").
			Where("id IN ?", userIDs).
			Find(&users).Error; err != nil {
			return nil, err
		}

		for _, user := range users {
			userIDMap[user.ID] = user.Name
		}
	}

	formattedLogs := make([]LogAdminItem, len(logs))
	for i, log := range logs {
		userName, exists := userIDMap[log.Uid]
		if !exists {
			userName = "未知用户"
		}

		formattedLogs[i] = LogAdminItem{
			ID:         log.ID,
			Uid:        log.Uid,
			Username:   userName,
			Content:    log.Content,
			ActionType: log.ActionType,
			IP:         log.IP,
			CreatedAt:  log.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return &LogAdminListResult{
		Total: int(total),
		List:  formattedLogs,
	}, nil
}

// --- 统计 ---

// LogAdminStatsItem 统计项
type LogAdminStatsItem struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

// LogAdminStatsResult 统计结果
type LogAdminStatsResult struct {
	Total  int                 `json:"total"`
	ByType []LogAdminStatsItem `json:"by_type"`
	ByUser []LogAdminStatsItem `json:"by_user"`
	ByDate []LogAdminStatsItem `json:"by_date"`
}

// ActionTypeLabel 操作类型的中文标签
var ActionTypeLabel = map[string]string{
	"container": "容器", "image": "镜像", "network": "网络",
	"volume": "卷", "file": "文件", "user": "用户",
	"config": "配置", "database": "数据库", "ftp": "FTP",
	"crontab": "定时任务", "web": "网站", "security": "安全",
	"terminal": "终端", "login": "登录", "other": "其他",
}

// GetLogAdminStats 查询日志统计（使用SQL聚合）
func GetLogAdminStats(tx *gorm.DB, startTime, endTime time.Time) (*LogAdminStatsResult, error) {
	timeFilter := ""
	args := []interface{}{}
	if !startTime.IsZero() {
		timeFilter += " AND created_at >= ?"
		args = append(args, startTime)
	}
	if !endTime.IsZero() {
		timeFilter += " AND created_at <= ?"
		args = append(args, endTime)
	}

	var total int64
	if err := BuildAdminLogQuery(tx, 0, "", "", startTime, endTime).Count(&total).Error; err != nil {
		return nil, err
	}
	result := &LogAdminStatsResult{Total: int(total)}

	type rawItem struct {
		Key   string `gorm:"column:key"`
		Count int    `gorm:"column:count"`
	}

	// 按操作类型
	var typeItems []rawItem
	typeArgs := make([]interface{}, len(args))
	copy(typeArgs, args)
	r := tx.Raw("SELECT COALESCE(NULLIF(action_type,''),'other') as key, COUNT(*) as count FROM log_admins WHERE 1=1"+timeFilter+" GROUP BY COALESCE(NULLIF(action_type,''),'other')", typeArgs...).Scan(&typeItems)
	if r.Error != nil {
		return nil, r.Error
	}
	for _, item := range typeItems {
		label := item.Key
		if l, ok := ActionTypeLabel[item.Key]; ok {
			label = l
		}
		result.ByType = append(result.ByType, LogAdminStatsItem{Key: label, Count: item.Count})
	}
	sort.Slice(result.ByType, func(i, j int) bool { return result.ByType[i].Count > result.ByType[j].Count })

	// 按用户
	var userItems []rawItem
	userArgs := make([]interface{}, len(args))
	copy(userArgs, args)
	r2 := tx.Raw("SELECT CAST(uid AS TEXT) as key, COUNT(*) as count FROM log_admins WHERE 1=1"+timeFilter+" GROUP BY uid", userArgs...).Scan(&userItems)
	if r2.Error != nil {
		return nil, r2.Error
	}
	userIDs := make([]uint, 0)
	for _, item := range userItems {
		if uid, err := strconv.Atoi(item.Key); err == nil && uid > 0 {
			userIDs = append(userIDs, uint(uid))
		}
	}
	userNameMap := make(map[uint]string)
	if len(userIDs) > 0 {
		var users []struct {
			ID   uint   `gorm:"column:id"`
			Name string `gorm:"column:name"`
		}
		if err := tx.Table("users").Select("id, name").Where("id IN ?", userIDs).Find(&users).Error; err == nil {
			for _, u := range users {
				userNameMap[u.ID] = u.Name
			}
		}
	}
	for i, item := range userItems {
		if uid, err := strconv.Atoi(item.Key); err == nil {
			if name := userNameMap[uint(uid)]; name != "" {
				userItems[i].Key = name
			} else {
				userItems[i].Key = "未知用户"
			}
		}
	}
	sort.Slice(userItems, func(i, j int) bool { return userItems[i].Count > userItems[j].Count })
	for _, item := range userItems {
		result.ByUser = append(result.ByUser, LogAdminStatsItem{Key: item.Key, Count: item.Count})
	}

	// 按日期（限制最多返回 LogStatsDateMaxDays 天）
	var dateItems []rawItem
	dateArgs := make([]interface{}, len(args))
	copy(dateArgs, args)
	r3 := tx.Raw("SELECT DATE(created_at) as key, COUNT(*) as count FROM log_admins WHERE 1=1"+timeFilter+" GROUP BY DATE(created_at) ORDER BY key DESC LIMIT ?", append(dateArgs, LogStatsDateMaxDays)...).Scan(&dateItems)
	if r3.Error != nil {
		return nil, r3.Error
	}
	for _, item := range dateItems {
		result.ByDate = append(result.ByDate, LogAdminStatsItem{Key: item.Key, Count: item.Count})
	}

	return result, nil
}

// --- 归档 ---

// ArchiveAndCleanOldLogs 分批归档并清理超过 retention 天的管理员日志
func ArchiveAndCleanOldLogs(tx *gorm.DB, retention int, archiveDir string) error {
	if retention <= 0 {
		retention = LogDefaultRetention
	}
	cutoff := time.Now().AddDate(0, 0, -retention)
	totalArchived := 0
	batchNum := 0

	for {
		var logs []LogAdmin
		if err := tx.Where("created_at < ?", cutoff).Order("id ASC").Limit(LogArchiveBatchSize).Find(&logs).Error; err != nil {
			return fmt.Errorf("查询过期日志失败: %w", err)
		}
		if len(logs) == 0 {
			break
		}

		if err := os.MkdirAll(archiveDir, 0755); err != nil {
			return fmt.Errorf("创建归档目录失败: %w", err)
		}

		data, err := json.Marshal(logs)
		if err != nil {
			return fmt.Errorf("序列化日志失败: %w", err)
		}

		batchNum++
		archiveName := fmt.Sprintf("logs_archive_%s_%02d.json.gz", time.Now().Format("20060102_150405"), batchNum)
		archivePath := filepath.Join(archiveDir, archiveName)
		tmpPath := archivePath + ".tmp"

		f, err := os.Create(tmpPath)
		if err != nil {
			return fmt.Errorf("创建归档文件失败: %w", err)
		}
		gw := gzip.NewWriter(f)
		if _, err := gw.Write(data); err != nil {
			gw.Close()
			f.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("写入归档文件失败: %w", err)
		}
		if err := gw.Close(); err != nil {
			f.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("写入归档文件失败: %w", err)
		}
		f.Close()

		// 先重命名归档文件，确保文件就绪后再删 DB，避免 rename 失败导致数据丢失
		if err := os.Rename(tmpPath, archivePath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("重命名归档文件失败: %w", err)
		}

		// 按ID删除，避免find/delete之间的竞态条件
		ids := make([]uint, len(logs))
		for i, l := range logs {
			ids[i] = l.ID
		}
		if err := tx.Where("id IN ?", ids).Delete(&LogAdmin{}).Error; err != nil {
			// DB删除失败但归档文件已写入，记录错误但不丢失归档
			log.Printf("[AUDIT] 归档文件已写入 %s 但删除DB记录失败: %v", archivePath, err)
			return fmt.Errorf("删除已归档日志失败（归档文件已保存到 %s）: %w", archivePath, err)
		}
		totalArchived += len(logs)
		// 暂停避免长时间持有SQLite写锁
		time.Sleep(100 * time.Millisecond)
	}

	if totalArchived > 0 {
		log.Printf("[AUDIT] archived %d old log entries in %d batch(es)", totalArchived, batchNum)
	}
	return nil
}

// --- 审计日志写入（不依赖 gin，供外部调用） ---

// WriteAuditLogEntry 写入审计日志（纯逻辑，不依赖 gin.Context）
func WriteAuditLogEntry(db *gorm.DB, uid uint, content, ip string) {
	if db == nil || uid == 0 || content == "" {
		return
	}
	actionType := DetectActionType(content)
	if err := CreateLogAdminWithType(db, uid, content, actionType, ip); err != nil {
		log.Printf("[AUDIT] 写入审计日志失败 (uid=%d, content=%s): %v", uid, content, err)
	}
}

// DetectActionType 根据日志内容自动检测操作类型
// 按优先级匹配：更具体的类型（longer/more specific keywords）优先
func DetectActionType(content string) string {
	typeRules := []struct {
		keywords []string
		typeName string
	}{
		// 具体操作优先匹配
		{[]string{"防火墙", "安全规则"}, "security"},
		{[]string{"定时任务", "计划任务"}, "crontab"},
		{[]string{"数据库"}, "database"},
		{[]string{"终端"}, "terminal"},
		{[]string{"登录"}, "login"},
		{[]string{"FTP"}, "ftp"},
		{[]string{"网站"}, "web"},
		{[]string{"容器"}, "container"},
		{[]string{"镜像"}, "image"},
		{[]string{"网络"}, "network"},
		{[]string{"挂载"}, "volume"},
		{[]string{"卷"}, "volume"},
		{[]string{"上传", "解压", "压缩", "重命名", "权限"}, "file"},
		{[]string{"文件"}, "file"},
		{[]string{"配置"}, "config"},
		{[]string{"密码"}, "user"},
		{[]string{"用户", "账户"}, "user"},
	}
	for _, rule := range typeRules {
		for _, kw := range rule.keywords {
			if strings.Contains(content, kw) {
				return rule.typeName
			}
		}
	}
	return "other"
}
