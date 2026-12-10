package system

import (
	"testing"

	"xiuadmin/internal/consts"
	"xiuadmin/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func TestCheckLoginUserStatus(t *testing.T) {
	cases := []struct {
		name   string
		status string
		want   int
	}{
		{name: "normal", status: consts.SysUserStatusNormal, want: gcode.CodeOK.Code()},
		{name: "empty legacy", status: "", want: gcode.CodeOK.Code()},
		{name: "disabled", status: consts.SysUserStatusDisable, want: consts.CodeUserDisabled.Code()},
		{name: "locked", status: consts.SysUserStatusLocked, want: consts.CodeUserLocked.Code()},
		{name: "expired", status: consts.SysUserStatusExpired, want: consts.CodeUserExpired.Code()},
		{name: "deleted", status: consts.SysUserStatusDeleted, want: consts.CodeUserDeleted.Code()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkLoginUserStatus(&entity.SysUser{Status: tc.status})
			if err == nil {
				if tc.want != gcode.CodeOK.Code() {
					t.Fatalf("expected code %d, got nil", tc.want)
				}
				return
			}
			if got := gerror.Code(err).Code(); got != tc.want {
				t.Fatalf("code = %d, want %d", got, tc.want)
			}
		})
	}
}
