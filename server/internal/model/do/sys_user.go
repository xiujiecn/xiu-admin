// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure of table sys_user for DAO operations like Where/Data.
type SysUser struct {
	g.Meta         `orm:"table:sys_user, do:true"`
	UserId         any         // 用户ID
	TenantId       any         // 租户编号
	DeptId         any         // 部门ID
	UserName       any         // 用户账号
	NickName       any         // 用户昵称
	UserType       any         // 用户类型（sys_user系统用户）
	MchNo          any         // 所属商户号（支付系统，MCH用户绑定；MGR用户为空）
	IsPayAdmin     any         // 是否支付系统用户（0否 1是）
	Email          any         // 用户邮箱
	Phonenumber    any         // 手机号码
	Sex            any         // 用户性别（0男 1女 2未知）
	Avatar         any         // 头像地址
	Salt           any         // 加密盐
	Password       any         // 密码(bcrypt)
	Status         any         // 帐号状态（1正常 0停用）
	LoginIp        any         // 最后登录IP
	LoginDate      *gtime.Time // 最后登录时间
	PwdUpdateDate  *gtime.Time // 密码最后修改时间
	ForcePwdChange any         // 是否强制改密（0否 1是）
	LoginFailCount any         // 连续登录失败次数
	LockTime       *gtime.Time // 账号锁定时间
	MfaEnabled     any         // 是否启用TOTP MFA（0否 1是）
	MfaSecret      any         // TOTP密钥(可加密)
	CreatedDept    any         // 创建部门
	CreatedBy      any         // 创建者
	CreatedAt      *gtime.Time // 创建时间
	UpdatedBy      any         // 更新者
	UpdatedAt      *gtime.Time // 更新时间
	DeletedBy      any         // 删除人
	DeletedAt      *gtime.Time // 删除时间
	Remark         any         // 备注
}
