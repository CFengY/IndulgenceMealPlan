package middleware

import (
	"IndulgenceMealPlan/config"
	"IndulgenceMealPlan/global"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestMain(m *testing.M) {
	global.Config = &config.Config{
		Jwt: config.JwtConfig{
			Secret:     "test-secret-key",
			Expiration: 3600,
			Name:       "Authorization",
		},
	}

	mr, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	defer mr.Close()
	global.Redis = redis.NewClient(&redis.Options{Addr: mr.Addr()})

	gin.SetMode(gin.TestMode)

	code := m.Run()
	os.Exit(code)
}

func TestGenerateToken(t *testing.T) {
	token, err := GenerateToken(1, "test-subject", "my-secret")

	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// 解析验证
	claims, err := ParseToken(token, "my-secret")
	require.NoError(t, err)
	assert.Equal(t, uint(1), claims.UserId)
	assert.Equal(t, "test-subject", claims.Subject)
}

func TestParseToken_ValidToken(t *testing.T) {
	token, err := GenerateToken(42, "user42", "secret123")
	require.NoError(t, err)

	claims, err := ParseToken(token, "secret123")
	require.NoError(t, err)
	assert.Equal(t, uint(42), claims.UserId)
}

func TestParseToken_WrongSecret(t *testing.T) {
	token, err := GenerateToken(1, "test", "correct-secret")
	require.NoError(t, err)

	_, err = ParseToken(token, "wrong-secret")
	assert.Error(t, err)
}

func TestParseToken_InvalidToken(t *testing.T) {
	_, err := ParseToken("invalid.token.here", "secret")
	assert.Error(t, err)
}

func TestVerifyJWTAdmin_NoToken(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/meals", nil)

	handler := VerifyJWTAdmin()
	handler(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.True(t, c.IsAborted())
}

// Keep the real GORM model scope and SQL builder; never open a database socket.
func stubUserQuery(t *testing.T, count int64, queryErr error) *int {
	t.Helper()
	original := global.DB
	t.Cleanup(func() { global.DB = original })
	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn: &sql.DB{}, SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true, Logger: logger.Discard})
	require.NoError(t, err)
	calls := 0
	err = db.Callback().Query().After("gorm:query").Register("test:active-account", func(tx *gorm.DB) {
		calls++
		statement := tx.Statement.SQL.String()
		assert.Contains(t, statement, "FROM `users`")
		assert.Contains(t, statement, "id = ?")
		assert.Contains(t, statement, "`deleted_at` IS NULL")
		assert.Equal(t, []any{uint(1)}, tx.Statement.Vars)
		if queryErr != nil {
			tx.AddError(queryErr)
			return
		}
		*tx.Statement.Dest.(*int64) = count
		tx.RowsAffected = 1
	})
	require.NoError(t, err)
	global.DB = db
	return &calls
}

func TestVerifyJWTAdmin_ValidToken(t *testing.T) {
	calls := stubUserQuery(t, 1, nil)
	token, err := GenerateToken(1, "test", global.Config.Jwt.Secret)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/meals", nil)
	c.Request.Header.Set("Authorization", "Bearer "+token)

	handler := VerifyJWTAdmin()
	handler(c)

	assert.Equal(t, http.StatusOK, w.Code)
	currentId, exists := c.Get("currentId")
	assert.True(t, exists)
	assert.Equal(t, uint(1), currentId)
	assert.Equal(t, 1, *calls)
}

func TestVerifyJWTAdmin_RequiresActiveAccount(t *testing.T) {
	for _, tc := range []struct {
		name     string
		queryErr error
		revoked  bool
		status   int
		calls    int
	}{
		{"missing or soft-deleted", nil, false, http.StatusUnauthorized, 1},
		{"database unavailable", errors.New("private database failure"), false, http.StatusServiceUnavailable, 1},
		{"logged out", nil, true, http.StatusUnauthorized, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := stubUserQuery(t, 0, tc.queryErr)
			token, err := GenerateToken(1, tc.name, global.Config.Jwt.Secret)
			require.NoError(t, err)
			if tc.revoked {
				key := "logout:" + token
				require.NoError(t, global.Redis.Set(t.Context(), key, "true", 0).Err())
				defer global.Redis.Del(t.Context(), key)
			}
			router := gin.New()
			router.GET("/protected", VerifyJWTAdmin(), func(c *gin.Context) {
				t.Error("rejected session reached protected handler")
			})
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, tc.calls, *calls)
			assert.NotContains(t, w.Body.String(), "private database failure")
			assert.NotContains(t, w.Body.String(), token)
		})
	}
}
