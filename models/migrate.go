package models

import "gorm.io/gorm"

// Migrate 执行数据库迁移
func Migrate(db *gorm.DB) error {
	db.Exec("DROP TABLE IF EXISTS monitors")
    return db.AutoMigrate(
        &User{},
        &LogAdmin{},
        &DBCredential{},
        &FTPUser{},
    )
}