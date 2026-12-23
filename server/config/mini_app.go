package config

// MiniApp 小程序公开接口配置
type MiniApp struct {
	// SignSecret 公开接口（如文案搜索）的验签密钥，与小程序端约定一致。
	// 为空时验签中间件直接拒绝所有请求（fail closed）。
	SignSecret string `mapstructure:"sign-secret" json:"sign-secret" yaml:"sign-secret"`
	// SignExpire 签名有效期（秒），时间戳超过该窗口视为重放，默认 300。
	SignExpire int `mapstructure:"sign-expire" json:"sign-expire" yaml:"sign-expire"`
}
