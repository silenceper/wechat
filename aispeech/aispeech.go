package aispeech

import (
	stdcontext "context"

	"github.com/silenceper/wechat/v2/aispeech/config"
	"github.com/silenceper/wechat/v2/aispeech/context"
	"github.com/silenceper/wechat/v2/aispeech/dialog"
	"github.com/silenceper/wechat/v2/cache"
	"github.com/silenceper/wechat/v2/credential"
)

// AISpeech 微信智能对话相关 API.
type AISpeech struct {
	ctx    *context.Context
	dialog *dialog.Dialog
}

// NewAISpeech 实例化智能对话 API.
func NewAISpeech(cfg *config.Config) *AISpeech {
	// dialog.NewAccessToken 直接读取 cfg.Cache。调用方未配置时，用局部副本
	// 提供默认内存缓存，不写回调用方传入的 cfg。
	tokenCfg := cfg
	if tokenCfg.Cache == nil {
		copied := *cfg
		copied.Cache = cache.NewMemory()
		tokenCfg = &copied
	}
	ctx := &context.Context{
		Config:                   cfg,
		AccessTokenContextHandle: dialog.NewAccessToken(tokenCfg),
	}
	return &AISpeech{ctx: ctx}
}

// GetContext get Context.
func (a *AISpeech) GetContext() *context.Context {
	return a.ctx
}

// SetAccessTokenHandle 自定义 access_token 获取方式.
func (a *AISpeech) SetAccessTokenHandle(accessTokenHandle credential.AccessTokenHandle) {
	a.ctx.AccessTokenContextHandle = credential.AccessTokenCompatibleHandle{
		AccessTokenHandle: accessTokenHandle,
	}
}

// SetAccessTokenContextHandle 自定义 access_token 获取方式.
func (a *AISpeech) SetAccessTokenContextHandle(accessTokenContextHandle credential.AccessTokenContextHandle) {
	a.ctx.AccessTokenContextHandle = accessTokenContextHandle
}

// GetAccessToken 获取 access token.
func (a *AISpeech) GetAccessToken() (string, error) {
	return a.ctx.GetAccessToken()
}

// GetAccessTokenContext 获取 access token.
func (a *AISpeech) GetAccessTokenContext(ctx stdcontext.Context) (string, error) {
	return a.ctx.GetAccessTokenContext(ctx)
}

// GetDialog 获取对话平台 API.
func (a *AISpeech) GetDialog() *dialog.Dialog {
	if a.dialog == nil {
		a.dialog = dialog.NewDialog(a.ctx)
	}
	return a.dialog
}
