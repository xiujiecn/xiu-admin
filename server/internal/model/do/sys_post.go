// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysPost is the golang structure of table sys_post for DAO operations like Where/Data.
type SysPost struct {
	g.Meta       `orm:"table:sys_post, do:true"`
	PostId       any         // 岗位ID
	TenantId     any         // 租户编号
	DeptId       any         // 部门id
	PostCode     any         // 岗位编码
	PostCategory any         // 岗位类别编码
	PostName     any         // 岗位名称
	PostSort     any         // 显示顺序
	Status       any         // 状态（1正常 0停用）
	CreatedDept  any         // 创建部门
	CreatedBy    any         // 创建者
	CreatedAt    *gtime.Time // 创建时间
	UpdatedBy    any         // 更新者
	UpdatedAt    *gtime.Time // 更新时间
	DeletedBy    any         // 删除人
	DeletedAt    *gtime.Time // 删除时间
	Remark       any         // 备注
}
