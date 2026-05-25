package models

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// LogAdmin 管理员日志
type LogAdmin struct {
	ID        uint      `gorm:"primaryKey;autoIncrement;type:integer" json:"id"`
	Uid       uint      `gorm:"type:int(11);default:0" json:"uid"`
	Content   string    `gorm:"type:varchar(255);default:''" json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// LogAdminItem 日志列表项
type LogAdminItem struct {
	ID        uint   `json:"id"`
	Uid       uint   `json:"uid"`
	Username  string `json:"username"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// LogAdminListResult 查询列表结果
type LogAdminListResult struct {
	Total int            `json:"total"`
	List  []LogAdminItem `json:"list"`
}

// CreateLogAdmin 创建日志
func CreateLogAdmin(tx *gorm.DB, uid uint, content string) error {
	if uid == 0 {
		return errors.New("uid是必传参数")
	}

	if content == "" {
		return errors.New("content是必传参数")
	}

	log := LogAdmin{
		Uid:       uid,
		Content:   content,
		CreatedAt: time.Now(),
	}

	return tx.Create(&log).Error
}

// GetLogAdminList 查询日志列表
func GetLogAdminList(tx *gorm.DB, offset, limit, uid int, content string) (*LogAdminListResult, error) {
	if offset < 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = 30
	}

	query := tx.Model(&LogAdmin{})

	if uid > 0 {
		query = query.Where("uid = ?", uid)
	}

	if content != "" {
		escaped := strings.ReplaceAll(content, "%", "\\%")
		escaped = strings.ReplaceAll(escaped, "_", "\\_")
		query = query.Where("content LIKE ?", "%"+escaped+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var logs []LogAdmin
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&logs).Error; err != nil {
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
			ID:        log.ID,
			Uid:       log.Uid,
			Username:  userName,
			Content:   log.Content,
			CreatedAt: log.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return &LogAdminListResult{
		Total: int(total),
		List:  formattedLogs,
	}, nil
}

// CleanOldLogs 清理超过 retention 天的管理员日志
func CleanOldLogs(tx *gorm.DB, retention int) error {
	if retention <= 0 {
		retention = 90
	}
	cutoff := time.Now().AddDate(0, 0, -retention)
	return tx.Where("created_at < ?", cutoff).Delete(&LogAdmin{}).Error
}
