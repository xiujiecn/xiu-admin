// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysTenantPackage is the golang structure of table sys_tenant_package for DAO operations like Where/Data.
type SysTenantPackage struct {
	g.Meta            `orm:"table:sys_tenant_package, do:true"`
	PackageId         any         // 租户套餐id
	PackageName       any         // 套餐名称
	MenuIds           any         // 关联菜单id
	Remark            any         // 备注
	MenuCheckStrictly any         // 菜单树选择项是否关联显示
	Status            any         // 状态（1正常 0停用）
	CreatedDept       any         // 创建部门
	CreatedBy         any         // 创建者
	CreatedAt         *gtime.Time // 创建时间
	UpdatedBy         any         // 更新者
	UpdatedAt         *gtime.Time // 更新时间
	DeletedBy         any         // 删除人
	DeletedAt         *gtime.Time // 删除时间
}
