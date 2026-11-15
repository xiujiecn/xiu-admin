// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure for table sys_user.
type SysUser struct {
	UserId         int64       `json:"userId"         orm:"user_id"          description:"用户ID"`
	TenantId       string      `json:"tenantId"       orm:"tenant_id"        description:"租户编号"`
	DeptId         int64       `json:"deptId"         orm:"dept_id"          description:"部门ID"`
	UserName       string      `json:"userName"       orm:"user_name"        description:"用户账号"`
	NickName       string      `json:"nickName"       orm:"nick_name"        description:"用户昵称"`
	UserType       string      `json:"userType"       orm:"user_type"        description:"用户类型（sys_user系统用户）"`
	MchNo          string      `json:"mchNo"          orm:"mch_no"           description:"所属商户号（支付系统，MCH用户绑定；MGR用户为空）"`
	IsPayAdmin     string      `json:"isPayAdmin"     orm:"is_pay_admin"     description:"是否支付系统用户（0否 1是）"`
	Email          string      `json:"email"          orm:"email"            description:"用户邮箱"`
	Phonenumber    string      `json:"phonenumber"    orm:"phonenumber"      description:"手机号码"`
	Sex            string      `json:"sex"            orm:"sex"              description:"用户性别（0男 1女 2未知）"`
	Avatar         string      `json:"avatar"         orm:"avatar"           description:"头像地址"`
	Salt           string      `json:"salt"           orm:"salt"             description:"加密盐"`
	Password       string      `json:"password"       orm:"password"         description:"密码(bcrypt)"`
	Status         string      `json:"status"         orm:"status"           description:"帐号状态（1正常 0停用）"`
	LoginIp        string      `json:"loginIp"        orm:"login_ip"         description:"最后登录IP"`
	LoginDate      *gtime.Time `json:"loginDate"      orm:"login_date"       description:"最后登录时间"`
	PwdUpdateDate  *gtime.Time `json:"pwdUpdateDate"  orm:"pwd_update_date"  description:"密码最后修改时间"`
	ForcePwdChange string      `json:"forcePwdChange" orm:"force_pwd_change" description:"是否强制改密（0否 1是）"`
	LoginFailCount int         `json:"loginFailCount" orm:"login_fail_count" description:"连续登录失败次数"`
	LockTime       *gtime.Time `json:"lockTime"       orm:"lock_time"        description:"账号锁定时间"`
	MfaEnabled     string      `json:"mfaEnabled"     orm:"mfa_enabled"      description:"是否启用TOTP MFA（0否 1是）"`
	MfaSecret      string      `json:"mfaSecret"      orm:"mfa_secret"       description:"TOTP密钥(可加密)"`
	CreatedDept    int64       `json:"createdDept"    orm:"created_dept"     description:"创建部门"`
	CreatedBy      int64       `json:"createdBy"      orm:"created_by"       description:"创建者"`
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:"创建时间"`
	UpdatedBy      int64       `json:"updatedBy"      orm:"updated_by"       description:"更新者"`
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       description:"更新时间"`
	DeletedBy      int64       `json:"deletedBy"      orm:"deleted_by"       description:"删除人"`
	DeletedAt      *gtime.Time `json:"deletedAt"      orm:"deleted_at"       description:"删除时间"`
	Remark         string      `json:"remark"         orm:"remark"           description:"备注"`
}
