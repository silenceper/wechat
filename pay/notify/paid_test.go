package notify

import (
	"testing"

	"github.com/silenceper/wechat/v2/pay/config"
	"github.com/silenceper/wechat/v2/util"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// buildSignedPaidResult 用与生产验签相同的签名串规则构造一条合法回调，
// 用于验证 Sign 判空修复不会影响正常验签。
func buildSignedPaidResult(key string) PaidResult {
	res := PaidResult{
		ReturnCode: strPtr("SUCCESS"),
		OutTradeNo: strPtr("out-trade-1"),
		TotalFee:   intPtr(100),
	}
	// 按字段名排序后：out_trade_no < return_code < total_fee。
	signStr := "out_trade_no=out-trade-1&return_code=SUCCESS&total_fee=100&key=" + key
	sign, err := util.CalculateSign(signStr, "", key)
	if err != nil {
		panic(err)
	}
	res.Sign = &sign
	return res
}

// TestPaidVerifySign_NilSign 复现 pay/notify/paid.go:99 的 nil 解引用：
// 畸形或手工构造的回调 XML 缺少 sign 字段时应返回 false 而不是 panic。
func TestPaidVerifySign_NilSign(t *testing.T) {
	notify := NewNotify(&config.Config{Key: "test-key"})
	res := PaidResult{
		ReturnCode: strPtr("SUCCESS"),
		OutTradeNo: strPtr("out-trade-1"),
		TotalFee:   intPtr(100),
		Sign:       nil,
	}

	if notify.PaidVerifySign(res) {
		t.Fatal("expected false when Sign is nil")
	}
}

func TestPaidVerifySign_EmptySign(t *testing.T) {
	notify := NewNotify(&config.Config{Key: "test-key"})
	res := PaidResult{
		ReturnCode: strPtr("SUCCESS"),
		Sign:       strPtr(""),
	}

	if notify.PaidVerifySign(res) {
		t.Fatal("expected false when Sign is empty")
	}
}

func TestPaidVerifySign_ValidSign(t *testing.T) {
	key := "test-key"
	notify := NewNotify(&config.Config{Key: key})
	res := buildSignedPaidResult(key)

	if !notify.PaidVerifySign(res) {
		t.Fatal("expected true for a correctly signed result")
	}
}

func TestPaidVerifySign_WrongSign(t *testing.T) {
	key := "test-key"
	notify := NewNotify(&config.Config{Key: key})
	res := buildSignedPaidResult(key)
	res.Sign = strPtr("INVALID")

	if notify.PaidVerifySign(res) {
		t.Fatal("expected false for a wrong signature")
	}
}
