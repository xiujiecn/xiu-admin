package system

import (
	"testing"

	v1 "xiuadmin/api/system/v1"
	"xiuadmin/internal/model"
	"xiuadmin/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/gvalid"
)

// 回归：OmitEmpty 曾导致 userId=0 时 where 条件被整条丢弃，退化为租户内批量更新。
func TestSysUser_ResetPassword_RejectsEmptyUserId(t *testing.T) {
	g.DB().SetDryRun(true)
	defer g.DB().SetDryRun(false)

	err := service.SysUser().ResetPassword(gctx.New(), 0, "123456")
	if err == nil {
		t.Fatal("userId=0 应被拒绝")
	}
	if gerror.Code(err) != gcode.CodeMissingParameter {
		t.Fatalf("应返回参数错误，实际: %v", err)
	}
}

func TestSysUser_Status_RejectsEmptyUserId(t *testing.T) {
	g.DB().SetDryRun(true)
	defer g.DB().SetDryRun(false)

	err := service.SysUser().Status(gctx.New(), &model.SysUserStatusParam{UserId: 0, Status: "1"})
	if err == nil {
		t.Fatal("userId=0 应被拒绝")
	}
	if gerror.Code(err) != gcode.CodeMissingParameter {
		t.Fatalf("应返回参数错误，实际: %v", err)
	}
}

func TestSysUser_ApiValidation_RejectsEmptyUserId(t *testing.T) {
	if err := gvalid.New().Data(&v1.ResetPasswordReq{}).Run(gctx.New()); err == nil {
		t.Fatal("ResetPasswordReq 空参数应校验失败")
	}
	if err := gvalid.New().Data(&model.SysUserStatusParam{}).Run(gctx.New()); err == nil {
		t.Fatal("SysUserStatusParam userId=0 应校验失败")
	}
}

func TestSysUser_ApiValidation_RejectsInvalidInput(t *testing.T) {
	invalid := []any{
		&model.SysUserAddModel{},
		&model.SysUserUpdateModel{},
		&v1.GetUserListByDeptIdReq{},
		&model.UpdateCurrentUserPasswordModel{},
		&model.SysUserRegisterModel{},
	}
	for _, data := range invalid {
		if err := gvalid.New().Data(data).Run(gctx.New()); err == nil {
			t.Fatalf("%T 应校验失败", data)
		}
	}
}

func TestSysUser_ApiValidation_AcceptsValidInput(t *testing.T) {
	userName := "test"
	nickName := "测试"
	sex := "1"
	status := "1"

	valid := []any{
		&model.SysUserAddModel{
			DeptId:      1,
			UserName:    "test",
			NickName:    "测试",
			Email:       "test@example.com",
			Phonenumber: "13800138000",
			Sex:         "1",
			Status:      "1",
		},
		&model.SysUserUpdateModel{
			UserId:   1,
			UserName: &userName,
			NickName: &nickName,
			Sex:      &sex,
			Status:   &status,
		},
		&model.SysUserStatusParam{UserId: 1, Status: "0"},
		&v1.ResetPasswordReq{UserId: 1, Password: "e10adc3949ba59abbe56e057f20f883e"},
	}
	for _, data := range valid {
		if err := gvalid.New().Data(data).Run(gctx.New()); err != nil {
			t.Fatalf("%T 不应校验失败: %v", data, err)
		}
	}
}

func TestSysUser_ServiceGuards_RejectInvalidInput(t *testing.T) {
	g.DB().SetDryRun(true)
	defer g.DB().SetDryRun(false)
	ctx := gctx.New()

	if _, err := service.SysUser().GetUserById(ctx, 0); err == nil {
		t.Fatal("GetUserById(0) 应被拒绝")
	}
	if _, err := service.SysUser().AddUser(ctx, &model.SysUserAddModel{}); err == nil {
		t.Fatal("AddUser 空参数应被拒绝")
	}
	if err := service.SysUser().UpdateUser(ctx, &model.SysUserUpdateModel{}); err == nil {
		t.Fatal("UpdateUser userId=0 应被拒绝")
	}
	if err := service.SysUser().DeleteUser(ctx, []int64{0}); err == nil {
		t.Fatal("DeleteUser 非法用户ID 应被拒绝")
	}
	if err := service.SysUser().UpdateCurrentUserPassword(ctx, &model.UpdateCurrentUserPasswordModel{}); err == nil {
		t.Fatal("UpdateCurrentUserPassword 空密码应被拒绝")
	}
	if err := service.SysUser().Register(ctx, &model.SysUserRegisterModel{}); err == nil {
		t.Fatal("Register 空参数应被拒绝")
	}
}
