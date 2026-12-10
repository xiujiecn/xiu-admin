// Package errorx
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package errorx

import (
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

func TestSafeMessage(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "db operation code",
			err:  gerror.NewCode(gcode.CodeDbOperationError, "INSERT INTO sys_config(...) VALUES(...)"),
			want: DefaultSystemMessage,
		},
		{
			name: "internal code",
			err:  gerror.NewCode(gcode.CodeInternalError, "panic"),
			want: DefaultSystemMessage,
		},
		{
			name: "sql text without db code",
			err:  gerror.New("get user failed: SELECT * FROM sys_user WHERE user_name='admin'"),
			want: DefaultSystemMessage,
		},
		{
			name: "hash text",
			err:  gerror.New("password=$2a$10$abcdef"),
			want: DefaultSystemMessage,
		},
		{
			name: "business message",
			err:  gerror.New("配置键名不能为空"),
			want: "配置键名不能为空",
		},
		{
			name: "nil",
			err:  nil,
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SafeMessage(tc.err); got != tc.want {
				t.Fatalf("SafeMessage() = %q, want %q", got, tc.want)
			}
		})
	}
}
