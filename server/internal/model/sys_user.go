// package model
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package model

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type SysUserMiniModel struct {
	g.Meta   `orm:"table:sys_user" description:"用户"`
	UserId   int64  `json:"userId"   orm:"user_id"   description:"用户ID"`
	UserName string `json:"userName" orm:"user_name" description:"用户账号"`
	NickName string `json:"nickName" orm:"nick_name" description:"用户昵称"`
	Avatar   string `json:"avatar"   orm:"avatar"    description:"头像地址"`
	TenantId string `json:"tenantId"    orm:"tenant_id"    description:"租户编号"`
	DeptId   int64  `json:"deptId"      orm:"dept_id"      description:"部门ID"`
}

type LoginUserOut struct {
	ID       int64   `json:"id"`
	Username string  `json:"username"`
	NickName string  `json:"nickName"`
	Avatar   string  `json:"avatar"`
	TenantId string  `json:"tenantId"    orm:"tenant_id"    description:"租户编号"`
	DeptId   int64   `json:"deptId"      orm:"dept_id"      description:"部门ID"`
	UUID     string  `json:"uuid"`
	RoleIds  []int64 `json:"roleIds"`
}

type UserListParam struct {
	TenantId    string   `json:"tenantId"    description:"租户编号"`
	UserId      int64    `json:"userId"      description:"用户ID"`
	DeptId      int64    `json:"deptId"      description:"部门ID"`
	DeptIdList  []int64  `json:"deptIdList"  description:"部门ID列表"`
	UserName    string   `json:"userName"    description:"用户账号"`
	NickName    string   `json:"nickName"    description:"用户昵称"`
	Email       string   `json:"email"       description:"用户邮箱"`
	Phonenumber string   `json:"phonenumber" description:"手机号码"`
	Status      string   `json:"status"      description:"帐号状态（1正常 0停用）"`
	CreatedAt   []string `json:"createdAt"   description:"创建时间"`
}

type SysUserListModel struct {
	UserId      int64             `json:"userId"      orm:"user_id"      description:"用户ID"`
	TenantId    string            `json:"tenantId"    orm:"tenant_id"    description:"租户编号"`
	DeptId      int64             `json:"deptId"      orm:"dept_id"      description:"部门ID"`
	UserName    string            `json:"userName"    orm:"user_name"    description:"用户账号"`
	NickName    string            `json:"nickName"    orm:"nick_name"    description:"用户昵称"`
	UserType    string            `json:"userType"    orm:"user_type"    description:"用户类型（sys_user系统用户）"`
	Email       string            `json:"email"       orm:"email"        description:"用户邮箱"`
	Phonenumber string            `json:"phonenumber" orm:"phonenumber"  description:"手机号码"`
	Sex         string            `json:"sex"         orm:"sex"          description:"用户性别（0男 1女 2未知）"`
	Avatar      string            `json:"avatar"      orm:"avatar"       description:"头像地址"`
	Status      string            `json:"status"      orm:"status"       description:"帐号状态（1正常 0停用）"`
	LoginIp     string            `json:"loginIp"     orm:"login_ip"     description:"最后登录IP"`
	LoginDate   *gtime.Time       `json:"loginDate"   orm:"login_date"   description:"最后登录时间"`
	CreatedDept int64             `json:"createdDept" orm:"created_dept" description:"创建部门"`
	CreatedBy   int64             `json:"createdBy"   orm:"created_by"   description:"创建者"`
	CreatedAt   *gtime.Time       `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	Remark      string            `json:"remark"      orm:"remark"       description:"备注"`
	DeptInfo    *SysDeptMiniModel `json:"deptInfo"    orm:"with:dept_id=dept_id"    description:"部门信息"`
}

type SysUserViewModel struct {
	UserId      int64               `json:"userId"      orm:"user_id"      description:"用户ID"`
	TenantId    string              `json:"tenantId"    orm:"tenant_id"    description:"租户编号"`
	DeptId      int64               `json:"deptId"      orm:"dept_id"      description:"部门ID"`
	UserName    string              `json:"userName"    orm:"user_name"    description:"用户账号"`
	NickName    string              `json:"nickName"    orm:"nick_name"    description:"用户昵称"`
	UserType    string              `json:"userType"    orm:"user_type"    description:"用户类型（sys_user系统用户）"`
	Email       string              `json:"email"       orm:"email"        description:"用户邮箱"`
	Phonenumber string              `json:"phonenumber" orm:"phonenumber"  description:"手机号码"`
	Sex         string              `json:"sex"         orm:"sex"          description:"用户性别（0男 1女 2未知）"`
	Avatar      string              `json:"avatar"      orm:"avatar"       description:"头像地址"`
	Status      string              `json:"status"      orm:"status"       description:"帐号状态（1正常 0停用）"`
	LoginIp     string              `json:"loginIp"     orm:"login_ip"     description:"最后登录IP"`
	LoginDate   *gtime.Time         `json:"loginDate"   orm:"login_date"   description:"最后登录时间"`
	CreatedDept int64               `json:"createdDept" orm:"created_dept" description:"创建部门"`
	CreatedBy   int64               `json:"createdBy"   orm:"created_by"   description:"创建者"`
	CreatedAt   *gtime.Time         `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	Remark      string              `json:"remark"      orm:"remark"       description:"备注"`
	DeptInfo    *SysDeptMiniModel   `json:"deptInfo"    orm:"with:dept_id=dept_id"    description:"部门信息"`
	Roles       []*SysRoleMiniModel `json:"roles"       description:"角色信息"`
	Posts       []*SysPostMiniModel `json:"posts"       description:"岗位信息"`
}

type UserProfileModel struct {
	SysUserViewModel
	CompanyInfo *SysDeptMiniModel `json:"companyInfo" orm:"with:dept_id=dept_id" description:"公司信息"`
}

type UpdateCurrentUserModel struct {
	NickName string `json:"nickName" v:"max-length:30#昵称最大长度30位"`
	Avatar   string `json:"avatar"   v:"max-length:255#头像地址最大长度255位"`
	Sex      string `json:"sex"      v:"in:0,1,2#性别值无效"`
}

type UpdateCurrentUserPasswordModel struct {
	OldPassword string `json:"oldPassword" v:"required|max-length:100#旧密码不能为空|旧密码长度超出限制"`
	NewPassword string `json:"newPassword" v:"required|max-length:100#新密码不能为空|新密码长度超出限制"`
}

type UpdateCurrentUserContactCodeModel struct {
	Contact      string `json:"contact"      v:"required|max-length:50#手机号或邮箱不能为空|手机号或邮箱最大长度50位" dc:"手机号或邮箱"`
	CaptchaID    string `json:"captchaID"    v:"required#图片验证码不能为空" dc:"图片验证码ID"`
	CaptchaValue string `json:"captchaValue" v:"required#图片验证码不能为空" dc:"图片验证码值"`
}

type UpdateCurrentUserContactModel struct {
	Contact string `json:"contact" v:"required|max-length:50#手机号或邮箱不能为空|手机号或邮箱最大长度50位" dc:"手机号或邮箱"`
	Code    string `json:"code"    v:"required#验证码不能为空" dc:"短信/邮箱验证码"`
}

type SysUserAddModel struct {
	TenantId    string      `json:"tenantId"    v:"max-length:20#租户编号最大长度20位" orm:"tenant_id"    description:"租户编号"`
	DeptId      int64       `json:"deptId"      v:"required|min:1#所属组织不能为空|所属组织ID无效" orm:"dept_id"      description:"部门ID"`
	UserName    string      `json:"userName"    v:"required|max-length:30#用户账号不能为空|用户账号最大长度30位" orm:"user_name"    description:"用户账号"`
	NickName    string      `json:"nickName"    v:"required|max-length:30#用户昵称不能为空|用户昵称最大长度30位" orm:"nick_name"    description:"用户昵称"`
	UserType    string      `json:"userType"    v:"max-length:10#用户类型最大长度10位" orm:"user_type"    description:"用户类型（sys_user系统用户）"`
	Email       string      `json:"email"       v:"email#请输入正确的邮箱" orm:"email"        description:"用户邮箱"`
	Phonenumber string      `json:"phonenumber" v:"regex:^1[3-9][0-9]{9}$#请输入正确的手机号码" orm:"phonenumber"  description:"手机号码"`
	Sex         string      `json:"sex"         v:"in:0,1,2#性别值无效" orm:"sex"          description:"用户性别（0男 1女 2未知）"`
	Avatar      string      `json:"avatar"      v:"max-length:255#头像地址最大长度255位" orm:"avatar"       description:"头像地址"`
	Salt        string      `json:"salt"        orm:"salt"         description:"加密盐"`
	Password    string      `json:"password"    v:"max-length:100#密码长度超出限制" orm:"password"     description:"密码"`
	Status      string      `json:"status"      v:"in:0,1#状态值无效" orm:"status"       description:"帐号状态（1正常 0停用）"`
	LoginIp     string      `json:"loginIp"     orm:"login_ip"     description:"最后登录IP"`
	LoginDate   *gtime.Time `json:"loginDate"   orm:"login_date"   description:"最后登录时间"`
	CreatedDept int64       `json:"createdDept" orm:"created_dept" description:"创建部门"`
	CreatedBy   int64       `json:"createdBy"   orm:"created_by"   description:"创建者"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedBy   int64       `json:"updatedBy"   orm:"updated_by"   description:"更新者"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`
	Remark      string      `json:"remark"      v:"max-length:500#备注最大长度500位" orm:"remark"       description:"备注"`
	PostIds     []int64     `json:"postIds"     orm:"post_ids"     description:"岗位ID列表"`
	RoleIds     []int64     `json:"roleIds"     orm:"role_ids"     description:"角色ID列表"`
}

type SysUserUpdateModel struct {
	UserId      int64       `json:"userId"      v:"required|min:1#用户ID不能为空|用户ID无效" orm:"user_id"      description:"用户ID"`
	DeptId      *int64      `json:"deptId"      v:"min:1#所属组织ID无效" orm:"dept_id"      description:"部门ID"`
	UserName    *string     `json:"userName"    v:"max-length:30#用户账号最大长度30位" orm:"user_name"    description:"用户账号"`
	NickName    *string     `json:"nickName"    v:"max-length:30#用户昵称最大长度30位" orm:"nick_name"    description:"用户昵称"`
	UserType    *string     `json:"userType"    v:"max-length:10#用户类型最大长度10位" orm:"user_type"    description:"用户类型（sys_user系统用户）"`
	Email       *string     `json:"email"       v:"email#请输入正确的邮箱" orm:"email"        description:"用户邮箱"`
	Phonenumber *string     `json:"phonenumber" v:"regex:^1[3-9][0-9]{9}$#请输入正确的手机号码" orm:"phonenumber"  description:"手机号码"`
	Sex         *string     `json:"sex"         v:"in:0,1,2#性别值无效" orm:"sex"          description:"用户性别（0男 1女 2未知）"`
	Avatar      *string     `json:"avatar"      v:"max-length:255#头像地址最大长度255位" orm:"avatar"       description:"头像地址"`
	Status      *string     `json:"status"      v:"in:0,1#状态值无效" orm:"status"       description:"帐号状态（1正常 0停用）"`
	UpdatedBy   *int64      `json:"updatedBy"   orm:"updated_by"   description:"更新者"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`
	Remark      *string     `json:"remark"      v:"max-length:500#备注最大长度500位" orm:"remark"       description:"备注"`
	PostIds     []int64     `json:"postIds"     orm:"post_ids"     description:"岗位ID列表"`
	RoleIds     []int64     `json:"roleIds"     orm:"role_ids"     description:"角色ID列表"`
}
type SysUserRegisterModel struct {
	UserName        string `json:"userName"        v:"max-length:30#用户账号最大长度30位" dc:"用户账号"`
	Contact         string `json:"contact"         v:"max-length:50#手机号或邮箱最大长度50位" dc:"手机号或邮箱"`
	Code            string `json:"code"            v:"max-length:32#验证码长度超出限制" dc:"短信/邮箱验证码"`
	Password        string `json:"password"        v:"required|max-length:100#密码不能为空|密码长度超出限制" dc:"密码"`
	ConfirmPassword string `json:"confirmPassword" v:"max-length:100#确认密码长度超出限制" dc:"确认密码"`
	CompanyName     string `json:"companyName"     v:"max-length:30#公司名称最大长度30位" dc:"公司名称"`
	TenantId        string `json:"tenantId"        v:"max-length:20#租户编号最大长度20位" dc:"租户编号"`
	CaptchaID       string `json:"captchaID"       dc:"兼容旧注册验证码ID"`
	CaptchaValue    string `json:"captchaValue"    dc:"兼容旧注册验证码值"`
}

type SysUserRegisterCodeModel struct {
	Contact      string `json:"contact"      v:"required|max-length:50#手机号或邮箱不能为空|手机号或邮箱最大长度50位" dc:"手机号或邮箱"`
	TenantId     string `json:"tenantId"     v:"max-length:20#租户编号最大长度20位" dc:"租户编号"`
	CaptchaID    string `json:"captchaID"    v:"required#图片验证码不能为空" dc:"图片验证码ID"`
	CaptchaValue string `json:"captchaValue" v:"required#图片验证码不能为空" dc:"图片验证码值"`
}

type SysUserStatusParam struct {
	UserId int64  `json:"userId" v:"required|min:1#用户ID不能为空|用户ID无效" dc:"用户ID"`
	Status string `json:"status" v:"required|in:0,1#状态不能为空|状态值无效" dc:"状态"`
}
