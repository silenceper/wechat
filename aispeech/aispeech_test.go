package aispeech

import (
	stdcontext "context"
	"testing"

	"github.com/silenceper/wechat/v2/aispeech/config"
	"github.com/silenceper/wechat/v2/cache"
)

type staticAccessToken struct {
	token string
}

func (s staticAccessToken) GetAccessToken() (string, error) {
	return s.token, nil
}

type staticAccessTokenContext struct {
	token string
}

type contextTokenKey struct{}

func (s staticAccessTokenContext) GetAccessToken() (string, error) {
	return s.GetAccessTokenContext(stdcontext.Background())
}

func (s staticAccessTokenContext) GetAccessTokenContext(ctx stdcontext.Context) (string, error) {
	if v := ctx.Value(contextTokenKey{}); v != nil {
		return v.(string), nil
	}
	return s.token, nil
}

func TestSetAccessTokenHandle(t *testing.T) {
	ai := NewAISpeech(&config.Config{Cache: cache.NewMemory()})
	ai.SetAccessTokenHandle(staticAccessToken{token: "custom-token"})

	token, err := ai.GetAccessToken()
	if err != nil {
		t.Fatalf("GetAccessToken error: %v", err)
	}
	if token != "custom-token" {
		t.Fatalf("bad token: %s", token)
	}
}

func TestSetAccessTokenContextHandle(t *testing.T) {
	ai := NewAISpeech(&config.Config{Cache: cache.NewMemory()})
	ai.SetAccessTokenContextHandle(staticAccessTokenContext{token: "custom-token"})

	ctx := stdcontext.WithValue(stdcontext.Background(), contextTokenKey{}, "context-token")
	token, err := ai.GetAccessTokenContext(ctx)
	if err != nil {
		t.Fatalf("GetAccessTokenContext error: %v", err)
	}
	if token != "context-token" {
		t.Fatalf("bad token: %s", token)
	}
}

// TestNewAISpeech_NilCacheDoesNotPanic 覆盖 aispeech/dialog/token.go:28 的同类 panic：
// 顶层构造器未设置 Cache 时，不应把 nil 传给 dialog.NewAccessToken 而 panic。
func TestNewAISpeech_NilCacheDoesNotPanic(t *testing.T) {
	cfg := &config.Config{AppID: "test-appid", Account: "test-account"}

	ai := NewAISpeech(cfg)

	ctx := ai.GetContext()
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
		t.Fatal("NewAISpeech must not write back to cfg.Cache")
	}
}
