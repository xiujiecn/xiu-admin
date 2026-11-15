// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJobLog is the golang structure of table sys_job_log for DAO operations like Where/Data.
type SysJobLog struct {
	g.Meta       `orm:"table:sys_job_log, do:true"`
	JobLogId     any         // 日志主键
	TenantId     any         // 租户编号
	JobId        any         // 任务ID
	JobName      any         // 任务名称
	JobGroup     any         // 任务组名
	InvokeTarget any         // 调用目标字符串
	JobParams    any         // 任务参数
	TriggerType  any         // 触发方式（1调度触发 2手动执行）
	Status       any         // 执行状态（0成功 1失败）
	Exception    any         // 异常信息
	StartTime    *gtime.Time // 开始时间
	StopTime     *gtime.Time // 结束时间
	CostTime     any         // 耗时(毫秒)
}
