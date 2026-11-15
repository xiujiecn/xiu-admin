// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysClient is the golang structure of table sys_client for DAO operations like Where/Data.
type SysClient struct {
	g.Meta        `orm:"table:sys_client, do:true"`
	Id            any         // id
	ClientId      any         // 客户端id
	ClientKey     any         // 客户端key
	ClientSecret  any         // 客户端秘钥
	GrantType     any         // 授权类型
	DeviceType    any         // 设备类型
	ActiveTimeout any         // token活跃超时时间
	Timeout       any         // token固定超时
	Status        any         // 状态（1正常 0停用）
	CreatedDept   any         // 创建部门
	CreatedBy     any         // 创建者
	CreatedAt     *gtime.Time // 创建时间
	UpdatedBy     any         // 更新者
	UpdatedAt     *gtime.Time // 更新时间
	DeletedBy     any         // 删除人
	DeletedAt     *gtime.Time // 删除时间
}
