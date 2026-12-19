package work

import (
	"testing"

	"github.com/silenceper/wechat/v2/work/config"
)

// TestNewWork_NilCacheDoesNotPanic 复现 issue #797/#583 的企业微信路径：
// 调用方未设置 Cache 时，构造器不应把 nil 传给 credential 构造器而 panic。
func TestNewWork_NilCacheDoesNotPanic(t *testing.T) {
	cfg := &config.Config{
		CorpID:     "test-corpid",
		CorpSecret: "test-corpsecret",
		AgentID:    "test-agentid",
	}

	wk := NewWork(cfg)

	ctx := wk.GetContext()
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
		t.Fatal("NewWork must not write back to cfg.Cache")
	}
}
