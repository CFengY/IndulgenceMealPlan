// Command migrate-passwords upgrades dormant accounts without waiting for login.
// Without -apply it only reports a count. No passwords are logged.
package main

import (
	"flag"
	"fmt"
	"os"

	"IndulgenceMealPlan/config"
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"IndulgenceMealPlan/service"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	apply := flag.Bool("apply", false, "将旧账号的密码原地升级为 Argon2id 哈希")
	flag.Parse()
	cfg, err := config.Load()
	if err != nil {
		fail("无法加载配置，请检查 config-myself.yaml")
	}
	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN()), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		fail("连接数据库失败")
	}
	if !db.Migrator().HasColumn(&model.User{}, "PasswordVersion") {
		fail("缺少 password_version 列，请先完成应用的表结构迁移")
	}
	// Include soft-deleted rows without restoring them.
	var count int64
	err = db.Unscoped().Model(&model.User{}).Where("password_version = ?", model.PasswordLegacy).Count(&count).Error
	if err != nil {
		fail("无法统计旧账号")
	}
	fmt.Printf("待升级记录数 %d\n", count)
	if !*apply || count == 0 {
		return
	}
	changed, err := migrate(db)
	fmt.Printf("本次已升级记录数 %d\n", changed)
	if err != nil {
		fail("迁移中断，已升级的记录仍然有效。请检查数据库后重试。")
	}
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

func migrate(db *gorm.DB) (int, error) {
	var lastID uint
	changed := 0
	for {
		var users []model.User
		err := db.Unscoped().Select("id", "password").
			Where("id > ? AND password_version = ?", lastID, model.PasswordLegacy).
			Order("id").Limit(50).Find(&users).Error
		if err != nil || len(users) == 0 {
			return changed, err
		}
		for i := range users {
			user := &users[i]
			lastID = user.ID
			hash, err := service.HashPassword(user.Password)
			user.Password = ""
			if err != nil {
				return changed, err
			}
			ok, err := repository.NewLoginRepository(db.Unscoped()).UpgradeLegacyPassword(user.ID, hash)
			if err != nil {
				return changed, err
			}
			if ok {
				changed++
			}
		}
	}
}
