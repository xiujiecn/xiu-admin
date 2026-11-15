// Package consts
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package consts

var (
	//  默认系统租客编号,禁止修改编号
	DefaultSystemTenantCode = "000000"
	SuperAdminRoleId        = int64(1)
)

var (
	// 状态: 1正常 0停用
	SysStatusNormal  = "1"
	SysStatusDisable = "0"
)

var (
	// 菜单状态: 1正常 0停用
	SysMenuStatusNormal  = "1"
	SysMenuStatusDisable = "0"
)

var (
	// 菜单类型: M目录 C菜单 F按钮
	SysMenuTypeDir  = "M"
	SysMenuTypeMenu = "C"
	SysMenuTypeBtn  = "F"
)

var (
	// 菜单可见: 1显示 0隐藏
	SysMenuVisibleShow = "1"
	SysMenuVisibleHide = "0"
)

var (
	// 菜单是否为外链: 0是 1否
	SysMenuIsFrameNo  = 1
	SysMenuIsFrameYes = 0
)

var (
	// 用户状态: 1正常 0停用（2锁定 3过期 4删除 保持不变）
	SysUserStatusNormal  = "1"
	SysUserStatusDisable = "0"
	SysUserStatusLocked  = "2"
	SysUserStatusExpired = "3"
	SysUserStatusDeleted = "4"
)

var (
	// 角色数据范围: 1全部数据权限 2自定数据权限 3本部门数据权限 4本部门及以下数据权限 5仅本人数据权限 6本部门及以下或本人数据权限 7本组织及本组织下一级数据权限 8本组织下一级数据权限
	SysRoleMenuDataScopeRole               = "0"
	SysRoleDataScopeAll                    = "1"
	SysRoleDataScopeCustom                 = "2"
	SysRoleDataScopeDept                   = "3"
	SysRoleDataScopeDeptAndBelow           = "4"
	SysRoleDataScopePersonal               = "5"
	SysRoleDataScopeDeptAndBelowOrPersonal = "6"
	SysRoleDataScopeOrgAndNextLevel        = "7"
	SysRoleDataScopeOrgNextLevel           = "8"
)

var (
	// 上传文件类型: 1文件 2图片
	SysUploadFileTypeFile = "file"
	SysUploadFileTypeImg  = "img"
)

var (
	// 新文件类型
	SysUploadNewFileTypeUserFile   = 1 // 用户文件
	SysUploadNewFileTypeUserImg    = 2 // 用户图片
	SysUploadNewFileTypeDeviceFile = 3 // 设备文件 ${device_key}
)
var (
	// 新文件类型路径
	SysUploadNewFileTypePathUserFile   = "user/file" // 用户文件
	SysUploadNewFileTypePathUserImg    = "user/img"  // 用户图片
	SysUploadNewFileTypePathDeviceFile = "device"    // 设备文件 ${device_key}
)
var (
	// 用户性别: 0男 1女 2未知
	SysUserSexMale    = "0"
	SysUserSexFemale  = "1"
	SysUserSexUnknown = "2"
)

var (
	// 用户类型: pc端  app端
	SysUserTypeSys = "sys_user"
	SysUserTypeAPP = "app_user"
)

var (
	// 部门状态: 1正常 0停用
	SysDeptStatusNormal  = "1"
	SysDeptStatusDisable = "0"
)

var (
	// 任务状态: 1正常 0停用
	SysJobStatusNormal  = "1"
	SysJobStatusDisable = "0"
)

var (
	// 计划执行策略 0不限制并发 1限制并发
	SysJobMisfirePolicyMulty = 1
	SysJobMisfirePolicyOnce  = 2
)

var (
	// 任务执行日志触发方式: 1调度触发 2手动执行
	SysJobLogTriggerCron   = 1
	SysJobLogTriggerManual = 2
	// 任务执行日志执行状态: 0成功 1失败
	SysJobLogStatusSuccess = 0
	SysJobLogStatusFailed  = 1
)
var (
	// 权限码前缀 x-check-permission
	SysCheckPermissionPrefix      = "cp"
	SysCheckPermissionRolePrefix  = "cpr:"             // 角色权限码前缀+角色权限
	SysCheckPermissionMenuPrefix  = "cpm:"             // 菜单权限码前缀+菜单权限
	SysCheckPermissionDeptPrefix  = "cpd:"             // 部门权限码前缀+部门编码
	SysCheckPermissionPostPrefix  = "cpp:"             // 岗位权限码前缀+岗位编码
	SysCheckPermissionUserPrefix  = "cpu:"             // 用户权限码前缀+用户名
	SysCheckPermissionCurrentUser = "cpc:current:user" // 当前登录用户默认权限
)
var StatusSlice = []int{0, 1}

var (
	// 公告范围: 1全部 2指定组织 3指定用户
	NoticeRangeAll  = 1
	NoticeRangeDept = 2
	NoticeRangeUser = 3
)

var (
	// 租户配置
	ConfigKeyTenantDefaultRegisterDeptId = "iot.register.dept"
	ConfigKeyTenantDefaultRegisterRoleId = "iot.register.role"
)

var (
	// 微信平台
	SourceWechatMp = "wechat_mp"
)
