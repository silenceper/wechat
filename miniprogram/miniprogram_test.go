package miniprogram

import (
	"testing"

	"github.com/silenceper/wechat/v2/miniprogram/config"
)

// TestNewMiniProgram_NilCacheDoesNotPanic 复现 issue #797/#583 的小程序路径：
// 调用方未设置 Cache 时，构造器不应把 nil 传给 credential 构造器而 panic。
func TestNewMiniProgram_NilCacheDoesNotPanic(t *testing.T) {
	for _, useStableAK := range []bool{false, true} {
		cfg := &config.Config{
			AppID:       "test-appid",
			AppSecret:   "test-secret",
			UseStableAK: useStableAK,
		}

		mp := NewMiniProgram(cfg)

		ctx := mp.GetContext()
		if ctx == nil {
			t.Fatal("GetContext() returned nil")
		}
		if ctx.AccessTokenContextHandle == nil {
			t.Fatal("AccessTokenContextHandle is nil")
		}
		if ctx.Config != cfg {
			t.Fatal("context should keep the original config")
		}
		if cfg.Cache != nil {
			t.Fatal("NewMiniProgram must not write back to cfg.Cache")
		}
	}
}
