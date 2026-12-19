package server

import (
	"strings"
	"testing"
)

// issue #750 case1：用户发送的内容里含未转义的嵌套 XML，
// 其中嵌套的 <![CDATA[...]]> 会让 Content 的 CDATA 提前闭合，
// 导致 "element <Content> closed by </status>"。
const issue750Case1 = `基于java的xmlbeans，解析下面的xml内容<message version="1.0"><header action="UPDATE" command="CP_INFO_SYNC_REQ" component-id="ICMS" sequence="968785bd565a43249e27542693ad90be" timestamp="20230609125504677"/><body><memo/><status><![CDATA[5]]></status><cp_name><![CDATA[华谊传媒]]></cp_name><code><![CDATA[CP0032]]></code><id><![CDATA[CP0032]]></id></body></message>`

// issue #750 case2：内容中含 XML 1.0 非法控制字符 0x02，
// 导致 "illegal character code U+0002"。
const issue750Case2 = "Heilongjiang Natural Science Founda\x02tion (ZD2022E001)帮我查一下这个基金的批准时间，课题名称和经费"

// buildTextMessage 构造一条微信风格 text 消息，content 放在 CDATA 中。
func buildTextMessage(content string) []byte {
	return []byte("<xml>\n" +
		"<ToUserName><![CDATA[toUser]]></ToUserName>\n" +
		"<FromUserName><![CDATA[fromUser]]></FromUserName>\n" +
		"<CreateTime>1348831860</CreateTime>\n" +
		"<MsgType><![CDATA[text]]></MsgType>\n" +
		"<Content><![CDATA[" + content + "]]></Content>\n" +
		"<MsgId>1234567890123456</MsgId>\n" +
		"</xml>")
}

func TestParseRequestMessageNestedXML(t *testing.T) {
	srv := &Server{}
	msg, err := srv.parseRequestMessage(buildTextMessage(issue750Case1))
	if err != nil {
		t.Fatalf("嵌套 XML 消息解析失败: %v", err)
	}
	if msg.Content != issue750Case1 {
		t.Errorf("Content 未正确保留\n got: %q\nwant: %q", msg.Content, issue750Case1)
	}
}

func TestParseRequestMessageControlChar(t *testing.T) {
	srv := &Server{}
	msg, err := srv.parseRequestMessage(buildTextMessage(issue750Case2))
	if err != nil {
		t.Fatalf("含控制字符消息解析失败: %v", err)
	}
	want := strings.ReplaceAll(issue750Case2, "\x02", "")
	if msg.Content != want {
		t.Errorf("Content 未正确保留\n got: %q\nwant: %q", msg.Content, want)
	}
}

func TestParseRequestMessageNormal(t *testing.T) {
	srv := &Server{}
	const normal = "这是一条普通的文本消息 hello world"
	msg, err := srv.parseRequestMessage(buildTextMessage(normal))
	if err != nil {
		t.Fatalf("正常消息解析失败: %v", err)
	}
	if msg.Content != normal {
		t.Errorf("Content 不正确\n got: %q\nwant: %q", msg.Content, normal)
	}
	if msg.MsgType != "text" {
		t.Errorf("MsgType 不正确: got %q, want %q", msg.MsgType, "text")
	}
	if msg.MsgID != 1234567890123456 {
		t.Errorf("MsgID 不正确: got %d", msg.MsgID)
	}
}
