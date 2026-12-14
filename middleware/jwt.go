package middleware

import (
	"IndulgenceMealPlan/global"
	"IndulgenceMealPlan/model"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

type JwtPayload struct {
	jwt.RegisteredClaims
	UserId uint
}

func GenerateToken(uid uint, subject string, secret string) (string, error) {
	claim := JwtPayload{
		UserId: uid,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "Auth_Server",                                 //签发者
			Subject:   subject,                                       //签发对象
			Audience:  jwt.ClaimStrings{"PC", "Wechat_Program"},      //签发受众
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)), //过期时间
			// NotBefore: jwt.NewNumericDate(time.Now().Add(time.Second)), //最早使用时间
			IssuedAt: jwt.NewNumericDate(time.Now()), //签发时间
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claim).SignedString([]byte(secret))
	return token, err
}

func ParseToken(token string, secret string) (*JwtPayload, error) {
	// 解析token
	parseToken, err := jwt.ParseWithClaims(token, &JwtPayload{}, func(token *jwt.Token) (i interface{}, err error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := parseToken.Claims.(*JwtPayload); ok && parseToken.Valid { // 校验token
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func VerifyJWTAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Request.Header.Get(global.Config.Jwt.Name)
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的Token"})
			c.Abort()
			return
		}

		// 处理Bearer前缀
		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		payLoad, err := ParseToken(token, global.Config.Jwt.Secret)
		if err != nil || payLoad.UserId == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "无效的Token"})
			return
		}

		ctx := c.Request.Context()
		if global.Redis == nil || global.DB == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "账号服务暂时不可用，请稍后重试"})
			return
		}
		loggedOut, err := global.Redis.Get(ctx, "logout:"+token).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "账号服务暂时不可用，请稍后重试"})
			return
		}
		if loggedOut == "true" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "无效的Token"})
			return
		}

		// 清理演示数据后，未过期的令牌也必须失效。GORM 默认排除软删除用户。
		var active int64
		if err := global.DB.WithContext(ctx).Model(&model.User{}).Where("id = ?", payLoad.UserId).Count(&active).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "账号服务暂时不可用，请稍后重试"})
			return
		}
		if active != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "账号不存在或已清理，请重新登录"})
			return
		}

		// 在上下文设置载荷信息
		c.Set("currentId", payLoad.UserId)
		c.Set("claims", payLoad)
		c.Next()
	}
}
