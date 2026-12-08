package contexts

import (
	"testing"
	"xiuadmin/internal/model"

	"github.com/gogf/gf/v2/os/gctx"
)

func TestIsSuperAdminRequiresSystemTenant(t *testing.T) {
	baseClaims := model.BaseClaims{
		TenantId: "000000",
		Roles:    []model.Role{{RoleId: 1}},
	}
	systemCtx := Set(gctx.New(), &model.Context{
		User: &model.Identity{BaseClaims: baseClaims},
	})
	if !IsSuperAdmin(systemCtx) {
		t.Fatal("系统租户的 role 1 应判定为超管")
	}

	baseClaims.TenantId = "888888"
	tenantCtx := Set(gctx.New(), &model.Context{
		User: &model.Identity{BaseClaims: baseClaims},
	})
	if IsSuperAdmin(tenantCtx) {
		t.Fatal("非系统租户的 role 1 不应判定为超管")
	}
}
