package system

import (
	"testing"
	"time"

	"xiuadmin/internal/library/mcache"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/gconv"
)

func TestVerifyRegisterCodeLimitsAttemptsAndConsumes(t *testing.T) {
	ctx := gctx.New()
	svc := &sSysUser{}
	tenantId := "000000"
	contact := "13900000000"
	codeKey := registerCodeCacheKey(tenantId, contact)
	tryKey := registerCodeTryCacheKey(tenantId, contact)
	_ = mcache.Remove(ctx, codeKey)
	_ = mcache.Remove(ctx, tryKey)

	if err := mcache.Set(ctx, codeKey, "123456", time.Minute); err != nil {
		t.Fatal(err)
	}
	// 连续 4 次错误后验证码仍有效；第 5 次错误后应作废。
	for i := 1; i <= 4; i++ {
		if err := svc.verifyRegisterCode(ctx, tenantId, contact, "000000"); err == nil {
			t.Fatalf("attempt %d: expected error", i)
		}
		if value, _ := mcache.Get(ctx, codeKey); gconv.String(value) == "" {
			t.Fatalf("attempt %d: code should still exist", i)
		}
	}
	err := svc.verifyRegisterCode(ctx, tenantId, contact, "000000")
	if err == nil || gerror.Code(err).Code() != 10007 {
		t.Fatalf("5th attempt: expected captcha error, got %v", err)
	}
	if value, _ := mcache.Get(ctx, codeKey); gconv.String(value) != "" {
		t.Fatal("code should be removed after too many attempts")
	}

	// 正确验证码应通过并一次性消费。
	if err = mcache.Set(ctx, codeKey, "654321", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err = svc.verifyRegisterCode(ctx, tenantId, contact, "654321"); err != nil {
		t.Fatalf("correct code should pass, got %v", err)
	}
	if value, _ := mcache.Get(ctx, codeKey); gconv.String(value) != "" {
		t.Fatal("code should be consumed")
	}
}
