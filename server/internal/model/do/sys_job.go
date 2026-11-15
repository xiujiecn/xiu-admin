// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJob is the golang structure of table sys_job for DAO operations like Where/Data.
type SysJob struct {
	g.Meta         `orm:"table:sys_job, do:true"`
	JobId          any         // 任务ID
	TenantId       any         // 租户编号
	JobName        any         // 任务名称
	JobParams      any         // 参数
	JobGroup       any         // 任务组名
	InvokeTarget   any         // 调用目标字符串
	CronExpression any         // cron执行表达式
	MisfirePolicy  any         // 计划执行策略（1多次执行 2执行一次）
	Concurrent     any         // 是否并发执行（0允许 1禁止）
	Status         any         // 状态（1正常 0停用）
	Remark         any         // 备注信息
	CreatedDept    any         // 创建部门
	CreatedBy      any         // 创建者
	CreatedAt      *gtime.Time // 创建时间
	UpdatedBy      any         // 更新者
	UpdatedAt      *gtime.Time // 更新时间
	DeletedBy      any         // 删除人
	DeletedAt      *gtime.Time // 删除时间
}
