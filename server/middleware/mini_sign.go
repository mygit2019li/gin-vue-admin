package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/gin-gonic/gin"
)

// MiniAppSign 小程序公开接口验签中间件。
//
// 签名规则（与小程序端 utils/security.js 的 generateSignature 一致）：
//   baseString = 按参数名字典序排列的业务参数 k=v（& 连接）
//                + "&app_id=" + appId + "&timestamp=" + timestamp + "&key=" + secret
//   sign       = hex(HMAC-SHA256(baseString, secret))
//
// query 需携带：业务参数（如 keyword）、app_id、timestamp、sign。
// timestamp 与服务器时间相差超过 SignExpire（默认 300s）视为重放拒绝。
// 密钥未配置时直接拒绝（fail closed），避免裸奔。
func MiniAppSign() gin.HandlerFunc {
	return func(c *gin.Context) {
		secret := global.GVA_CONFIG.MiniApp.SignSecret
		if secret == "" {
			response.FailWithMessage("接口未配置验签密钥", c)
			c.Abort()
			return
		}
		expire := global.GVA_CONFIG.MiniApp.SignExpire
		if expire <= 0 {
			expire = 300
		}

		timestamp := c.Query("timestamp")
		sign := c.Query("sign")
		appId := c.Query("app_id")
		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil || ts == 0 {
			response.FailWithMessage("验签参数错误", c)
			c.Abort()
			return
		}
		if diff := time.Now().Unix() - ts; diff > int64(expire) || diff < -int64(expire) {
			response.FailWithMessage("签名已过期", c)
			c.Abort()
			return
		}

		// 业务参数按字典序拼接（当前公开接口只有 keyword，后续加参数需保持两端一致）
		params := map[string]string{}
		for key := range c.Request.URL.Query() {
			if key == "app_id" || key == "timestamp" || key == "sign" {
				continue
			}
			params[key] = c.Query(key)
		}
		keys := make([]string, 0, len(params))
		for key := range params {
			keys = append(keys, key)
		}
		// 排序
		for i := 0; i < len(keys); i++ {
			for j := i + 1; j < len(keys); j++ {
				if keys[j] < keys[i] {
					keys[i], keys[j] = keys[j], keys[i]
				}
			}
		}
		baseString := ""
		for i, key := range keys {
			if i > 0 {
				baseString += "&"
			}
			baseString += key + "=" + params[key]
		}
		baseString += "&app_id=" + appId + "&timestamp=" + timestamp + "&key=" + secret

		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(baseString))
		expected := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(expected), []byte(sign)) {
			global.GVA_LOG.Warn(fmt.Sprintf("小程序接口验签失败: %s %s", c.FullPath(), c.ClientIP()))
			response.FailWithMessage("签名校验失败", c)
			c.Abort()
			return
		}
		c.Next()
	}
}

// MiniAppLimit 小程序公开接口限流：按真实客户端 IP 限频。
// 依赖 initialize/router.go 里配置的 SetTrustedProxies 正确解析 ClientIP。
// Redis 未启用时 DefaultCheckOrMark 直接放行，不会误伤。
func MiniAppLimit() gin.HandlerFunc {
	return LimitConfig{
		GenerationKey: DefaultGenerationKey,
		CheckOrMark:   DefaultCheckOrMark,
		Expire:        60, // 窗口 60 秒
		Limit:         30, // 每 IP 每窗口最多 30 次
	}.LimitWithTime()
}
