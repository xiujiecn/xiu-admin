package system

import "testing"

func TestMaskSensitiveResult(t *testing.T) {
	data := map[string]any{
		"accessToken": "jwt-token",
		"nested": map[string]any{
			"password": "plain",
			"safe":     "value",
		},
		"list": []any{
			map[string]any{"token": "nested-token", "name": "demo"},
		},
	}

	masked := maskSensitiveResult(data).(map[string]any)
	if masked["accessToken"] != "******" {
		t.Fatalf("accessToken 未脱敏: %v", masked["accessToken"])
	}
	nested := masked["nested"].(map[string]any)
	if nested["password"] != "******" || nested["safe"] != "value" {
		t.Fatalf("嵌套字段脱敏不正确: %v", nested)
	}
	list := masked["list"].([]any)
	item := list[0].(map[string]any)
	if item["token"] != "******" || item["name"] != "demo" {
		t.Fatalf("数组字段脱敏不正确: %v", item)
	}
}
