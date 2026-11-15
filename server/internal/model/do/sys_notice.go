// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysNotice is the golang structure of table sys_notice for DAO operations like Where/Data.
type SysNotice struct {
	g.Meta        `orm:"table:sys_notice, do:true"`
	NoticeId      any         // 公告ID
	TenantId      any         // 租户编号
	NoticeTitle   any         // 公告标题
	NoticeType    any         // 公告类型（1通知 2公告）
	NoticeContent []byte      // 公告内容
	Status        any         // 公告状态（1正常 0关闭）
	NoticeRange   any         // 通知范围（1全员 2指定机构 3指定用户）
	DeptIds       any         // 通知机构ID列表JSON
	UserIds       any         // 通知用户ID列表JSON
	CreatedDept   any         // 创建部门
	CreatedBy     any         // 创建者
	CreatedAt     *gtime.Time // 创建时间
	UpdatedBy     any         // 更新者
	UpdatedAt     *gtime.Time // 更新时间
	Remark        any         // 备注
}
