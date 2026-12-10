// Package bcache
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package bcache

import (
	"strings"
	"testing"
)

func TestLoginFailAccountKeyNormalizesUsername(t *testing.T) {
	first := LoginFailAccountKey("000000", " Admin ", "203.0.113.9")
	second := LoginFailAccountKey("000000", "admin", "203.0.113.9")
	if first != second {
		t.Fatalf("account key should ignore username case/space: %q != %q", first, second)
	}
	if strings.Contains(first, "admin") {
		t.Fatalf("account key should not contain plaintext username: %q", first)
	}
	if LoginFailAccountKey("000001", "admin", "203.0.113.9") == first {
		t.Fatal("account key must include tenant id")
	}
	if LoginFailAccountKey("000000", "admin", "203.0.113.10") == first {
		t.Fatal("account key must include source ip")
	}
}

func TestLoginFailIpKey(t *testing.T) {
	if got := LoginFailIpKey("203.0.113.9"); !strings.Contains(got, "203.0.113.9") {
		t.Fatalf("ip key should contain ip: %q", got)
	}
}
