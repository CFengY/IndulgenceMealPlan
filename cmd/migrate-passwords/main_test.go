//go:build integration

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"IndulgenceMealPlan/model"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMigrateDormantAccounts(t *testing.T) {
	socket := os.Getenv("MEAL_AUTH_TEST_SOCKET")
	if socket == "" {
		t.Skip("requires a disposable MySQL socket")
	}
	socket, err := filepath.EvalSymlinks(socket)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(socket, "/private/tmp/") || strings.HasPrefix(socket, "/tmp/"))
	require.NotContains(t, socket, ")")
	require.Equal(t, "mysql.sock", filepath.Base(socket))
	db, err := gorm.Open(mysql.Open("root@unix("+socket+")/meal_batch_test?charset=utf8mb4&parseTime=True"), &gorm.Config{Logger: logger.Discard})
	require.NoError(t, err)
	require.False(t, db.Migrator().HasTable(&model.User{}))
	require.NoError(t, db.AutoMigrate(&model.User{}))
	// More than one page, including a soft-deleted account.
	for i := 0; i < 51; i++ {
		u := model.User{Username: "test-" + string(rune('一'+i)), Password: "generated-test-password"}
		require.NoError(t, db.Create(&u).Error)
		if i == 1 {
			require.NoError(t, db.Delete(&u).Error)
		}
	}
	changed, err := migrate(db)
	require.NoError(t, err)
	require.Equal(t, 51, changed)
	again, err := migrate(db)
	require.NoError(t, err)
	require.Zero(t, again)
	var upgraded, visible int64
	require.NoError(t, db.Unscoped().Model(&model.User{}).Where("password_version = ? AND password LIKE ?", model.PasswordArgon2idV1, "$argon2id$%").Count(&upgraded).Error)
	require.EqualValues(t, 51, upgraded)
	require.NoError(t, db.Model(&model.User{}).Count(&visible).Error)
	require.EqualValues(t, 50, visible)
}
