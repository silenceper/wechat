package officialaccount

import (
	"testing"

	"github.com/silenceper/wechat/v2/officialaccount/config"
)

// TestNewOfficialAccount_NilCacheDoesNotPanic 复现 issue #797/#583：
// 调用方未设置 Cache 时，构造器不应把 nil 传给 credential 构造器而 panic。
func TestNewOfficialAccount_NilCacheDoesNotPanic(t *testing.T) {
	for _, useStableAK := range []bool{false, true} {
		cfg := &config.Config{
			AppID:       "test-appid",
			AppSecret:   "test-secret",
			UseStableAK: useStableAK,
		}

		oa := NewOfficialAccount(cfg)

		ctx := oa.GetContext()
		if ctx == nil {
			t.Fatal("GetContext() returned nil")
		}
		if ctx.AccessTokenHandle == nil {
			t.Fatal("AccessTokenHandle is nil")
		}
		if ctx.Config != cfg {
			t.Fatal("context should keep the original config")
		}
		if cfg.Cache != nil {
			t.Fatal("NewOfficialAccount must not write back to cfg.Cache")
		}
	}
}
