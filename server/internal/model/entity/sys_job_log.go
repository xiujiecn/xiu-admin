// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysJobLog is the golang structure for table sys_job_log.
type SysJobLog struct {
	JobLogId     int64       `json:"jobLogId"     orm:"job_log_id"    description:"日志主键"`
	TenantId     string      `json:"tenantId"     orm:"tenant_id"     description:"租户编号"`
	JobId        int64       `json:"jobId"        orm:"job_id"        description:"任务ID"`
	JobName      string      `json:"jobName"      orm:"job_name"      description:"任务名称"`
	JobGroup     string      `json:"jobGroup"     orm:"job_group"     description:"任务组名"`
	InvokeTarget string      `json:"invokeTarget" orm:"invoke_target" description:"调用目标字符串"`
	JobParams    string      `json:"jobParams"    orm:"job_params"    description:"任务参数"`
	TriggerType  int         `json:"triggerType"  orm:"trigger_type"  description:"触发方式（1调度触发 2手动执行）"`
	Status       int         `json:"status"       orm:"status"        description:"执行状态（0成功 1失败）"`
	Exception    string      `json:"exception"    orm:"exception"     description:"异常信息"`
	StartTime    *gtime.Time `json:"startTime"    orm:"start_time"    description:"开始时间"`
	StopTime     *gtime.Time `json:"stopTime"     orm:"stop_time"     description:"结束时间"`
	CostTime     int64       `json:"costTime"     orm:"cost_time"     description:"耗时(毫秒)"`
}
