//go:build integration

package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"IndulgenceMealPlan/config"
	"IndulgenceMealPlan/global"
	"IndulgenceMealPlan/handler"
	"IndulgenceMealPlan/middleware"
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"IndulgenceMealPlan/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Match the original table before AutoMigrate adds the password version.
type legacyUser struct {
	gorm.Model
	Username string `gorm:"type:varchar(50);unique;not null"`
	Password string `gorm:"type:varchar(255);not null"`
}

func (*legacyUser) TableName() string { return "users" }

type storedPassword struct {
	ID              uint
	Password        string
	PasswordVersion int
}

// Both first reads must observe version 0. The embedded production repository
// handles every write and all retries, including compare-and-swap conflicts.
type synchronizedLoginRepo struct {
	*repository.LoginRepository
	reads    atomic.Int32
	both     chan struct{}
	timedOut atomic.Bool
}

func (r *synchronizedLoginRepo) GetUserByUsername(name string) (*model.User, error) {
	u, err := r.LoginRepository.GetUserByUsername(name)
	if err != nil || name != "yf_concurrent" {
		return u, err
	}
	switch r.reads.Add(1) {
	case 1:
		select {
		case <-r.both:
		case <-time.After(5 * time.Second):
			r.timedOut.Store(true)
		}
	case 2:
		close(r.both)
	}
	return u, nil
}

func TestMySQLAuthMigration(t *testing.T) {
	sock := os.Getenv("MEAL_AUTH_TEST_SOCKET")
	if sock == "" {
		t.Skip("private test socket not configured")
	}
	clean, err := filepath.EvalSymlinks(sock)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(clean, "/private/tmp/") || strings.HasPrefix(clean, "/tmp/"))
	require.Equal(t, "mysql.sock", filepath.Base(clean))
	require.NotContains(t, clean, ")")
	info, err := os.Stat(clean)
	require.NoError(t, err)
	require.True(t, info.Mode()&os.ModeSocket != 0)
	db, err := gorm.Open(mysql.Open("root@unix("+clean+")/meal_auth_test?charset=utf8mb4&parseTime=True&loc=Local"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = pool.Close() })
	var dbName string
	var tables int
	require.NoError(t, db.Raw("SELECT DATABASE()").Scan(&dbName).Error)
	require.Equal(t, "meal_auth_test", dbName)
	require.NoError(t, db.Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE()").Scan(&tables).Error)
	require.Zero(t, tables, "requires a fresh disposable test database")
	require.NoError(t, db.Migrator().CreateTable(&legacyUser{}))
	require.False(t, db.Migrator().HasColumn(&legacyUser{}, "password_version"))
	const pwd = "YfFixtureOnly-123!"
	legacy := legacyUser{Username: "yf_legacy", Password: pwd}
	concurrent := legacyUser{Username: "yf_concurrent", Password: pwd}
	long := legacyUser{Username: "yf_long", Password: strings.Repeat("中文", 20) + "-fixture"}
	prefix := legacyUser{Username: "yf_prefix", Password: "$argon2id$legacy-fixture"}
	for _, u := range []*legacyUser{&legacy, &concurrent, &long, &prefix} {
		require.NoError(t, db.Create(u).Error)
		require.NotZero(t, u.ID)
	}

	migrate := func() {
		t.Helper()
		require.NoError(t, db.AutoMigrate(&model.User{}, &model.Meal{}, &model.Post{}, &model.HealthProfile{}, &model.PlannedIndulgenceMeal{}))
	}
	migrate()
	require.True(t, db.Migrator().HasColumn(&model.User{}, "password_version"))
	read := func(name string) storedPassword {
		t.Helper()
		var s storedPassword
		require.NoError(t, db.Table("users").Select("id,password,password_version").Where("username = ?", name).Take(&s).Error)
		return s
	}
	start := read(legacy.Username)
	require.Equal(t, legacy.ID, start.ID)
	require.Zero(t, start.PasswordVersion)
	require.True(t, start.Password == pwd)
	t.Log("Legacy schema migration preserves old IDs and defaults existing rows to version zero")

	previousConfig := global.Config
	previousMode := gin.Mode()
	t.Cleanup(func() { global.Config = previousConfig; gin.SetMode(previousMode) })
	gin.SetMode(gin.TestMode)
	const key = "ephemeral-httptest-key-for-local-integration-only"
	global.Config = &config.Config{Jwt: config.JwtConfig{Secret: key, Expiration: 3600, Name: "Authorization"}}
	repo := &synchronizedLoginRepo{LoginRepository: repository.NewLoginRepository(db), both: make(chan struct{})}
	h := handler.NewLoginHandler(service.NewLoginService(repo))
	router := gin.New()
	router.POST("/api/v1/auth/register", h.Register)
	router.POST("/api/v1/auth/login", h.Login)
	call := func(action, name, password string) *httptest.ResponseRecorder {
		form := url.Values{"username": {name}, "password": {password}}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+action, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	accept := func(w *httptest.ResponseRecorder, name string, status int) storedPassword {
		t.Helper()
		require.Equal(t, status, w.Code)
		var body struct {
			Data struct {
				UserID          uint
				Username, Token string
			}
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.Equal(t, name, body.Data.Username)
		require.NotZero(t, body.Data.UserID)
		require.NotEmpty(t, body.Data.Token)
		claims, err := middleware.ParseToken(body.Data.Token, key)
		require.NoError(t, err)
		require.Equal(t, body.Data.UserID, claims.UserId)
		s := read(name)
		require.Equal(t, s.ID, body.Data.UserID)
		require.Equal(t, 1, s.PasswordVersion)
		require.True(t, strings.HasPrefix(s.Password, "$argon2id$"))
		for _, secret := range []string{"password", "$argon2id$", pwd, s.Password, long.Password, prefix.Password} {
			require.False(t, strings.Contains(w.Body.String(), secret), "response must not include password material")
		}
		return s
	}
	deny := func(name, bad string) {
		t.Helper()
		w := call("login", name, bad)
		require.Equal(t, http.StatusUnauthorized, w.Code)
		require.False(t, strings.Contains(w.Body.String(), "token") || strings.Contains(w.Body.String(), bad) || strings.Contains(w.Body.String(), "$argon2id$"))
	}

	deny(legacy.Username, pwd+"wrong")
	require.True(t, start == read(legacy.Username), "failed login changed old credentials")
	migrated := accept(call("login", legacy.Username, pwd), legacy.Username, http.StatusOK)
	require.Equal(t, legacy.ID, migrated.ID)
	deny(legacy.Username, migrated.Password)
	deny(legacy.Username, pwd+"wrong")
	require.True(t, migrated == accept(call("login", legacy.Username, pwd), legacy.Username, http.StatusOK), "subsequent login rewrote hash")
	t.Log("Wrong password leaves legacy row unchanged; valid login upgrades in place; hashed login and signed JWT verified")
	for _, u := range []legacyUser{long, prefix} {
		got := accept(call("login", u.Username, u.Password), u.Username, http.StatusOK)
		require.Equal(t, u.ID, got.ID)
		accept(call("login", u.Username, u.Password), u.Username, http.StatusOK)
	}
	t.Log("Long Unicode and hash-like legacy plaintext passwords remain usable")
	salts := map[string]bool{}
	for _, name := range []string{"yf_first", "yf_second"} {
		s := accept(call("register", name, pwd), name, http.StatusCreated)
		parts := strings.Split(s.Password, "$")
		require.Len(t, parts, 6)
		require.NotEmpty(t, parts[4])
		require.False(t, salts[parts[4]], "different accounts reused a salt")
		salts[parts[4]] = true
		accept(call("login", name, pwd), name, http.StatusOK)
	}
	t.Log("Both new accounts persisted directly in version one with distinct salts")
	require.Zero(t, read(concurrent.Username).PasswordVersion)
	responses := make(chan *httptest.ResponseRecorder, 2)
	for i := 0; i < 2; i++ {
		go func() { responses <- call("login", concurrent.Username, pwd) }()
	}
	one, two := <-responses, <-responses
	require.False(t, repo.timedOut.Load(), "concurrent old-credential reads failed to rendezvous")
	a := accept(one, concurrent.Username, http.StatusOK)
	b := accept(two, concurrent.Username, http.StatusOK)
	require.Equal(t, concurrent.ID, a.ID)
	require.True(t, a == b)
	accept(call("login", concurrent.Username, pwd), concurrent.Username, http.StatusOK)
	t.Log("Two simultaneous successful logins observed the same old password and both completed migration")
	migrate()
	require.True(t, migrated == read(legacy.Username), "repeat AutoMigrate changed migrated user")
	var oldCount int64
	require.NoError(t, db.Table("users").Where("password_version <> 1 OR password_version IS NULL").Count(&oldCount).Error)
	require.Zero(t, oldCount)
	t.Log("Repeated AutoMigrate preserved all six upgraded or newly created users")
}
