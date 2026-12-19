package order

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestConfigJSONTimestampTag 验证 JS Bridge 的 Config 使用 timeStamp（大写 S）。
// getBrandWCPayRequest 要求 timeStamp，签名串也使用 timeStamp，
// 因此序列化出的 JSON key 必须与之一致，且不能出现小写的 timestamp。
func TestConfigJSONTimestampTag(t *testing.T) {
	cfg := Config{
		Timestamp: "1234567890",
		NonceStr:  "nonce",
		PrePayID:  "prepay_id",
		SignType:  "MD5",
		Package:   "prepay_id=prepay_id",
		PaySign:   "sign",
	}

	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("json.Marshal(Config) error: %v", err)
	}
	got := string(b)
	t.Logf("Config JSON: %s", got)

	if !strings.Contains(got, `"timeStamp":"1234567890"`) {
		t.Errorf("Config JSON 缺少 timeStamp key: %s", got)
	}
	if strings.Contains(got, `"timestamp"`) {
		t.Errorf("Config JSON 不应包含小写 timestamp key: %s", got)
	}
}

// TestConfigForAppJSONTimestampTag 验证 App 支付参数仍使用小写 timestamp。
// 官方 App 支付 API 要求 timestamp（小写 t），防止修复 #535 时误改此处。
func TestConfigForAppJSONTimestampTag(t *testing.T) {
	cfg := ConfigForApp{
		AppID:     "appid",
		MchID:     "mchid",
		PrePayID:  "prepay_id",
		Package:   "Sign=WXPay",
		NonceStr:  "nonce",
		Timestamp: "1234567890",
		Sign:      "sign",
	}

	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("json.Marshal(ConfigForApp) error: %v", err)
	}
	got := string(b)
	t.Logf("ConfigForApp JSON: %s", got)

	if !strings.Contains(got, `"timestamp":"1234567890"`) {
		t.Errorf("ConfigForApp JSON 应保留小写 timestamp key: %s", got)
	}
	if strings.Contains(got, `"timeStamp"`) {
		t.Errorf("ConfigForApp JSON 不应出现 timeStamp key: %s", got)
	}
}
