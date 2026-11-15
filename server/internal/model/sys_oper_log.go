// package model
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package model

import (
	"xiuadmin/internal/model/entity"
	"xiuadmin/internal/model/request"

	"github.com/gogf/gf/v2/os/gtime"
)

type SysOperLogViewModel struct {
	entity.SysOperLog
}

type SysOperLogListModel struct {
	OperId        int64       `json:"operId"        orm:"oper_id"        description:"日志主键"`
	TenantId      string      `json:"tenantId"      orm:"tenant_id"      description:"租户编号"`
	Title         string      `json:"title"         orm:"title"          description:"模块标题"`
	BusinessType  int         `json:"businessType"  orm:"business_type"  description:"业务类型（0其它 1新增 2修改 3删除）"`
	Method        string      `json:"method"        orm:"method"         description:"方法名称"`
	RequestMethod string      `json:"requestMethod" orm:"request_method" description:"请求方式"`
	OperatorType  int         `json:"operatorType"  orm:"operator_type"  description:"操作类别（0其它 1后台用户 2手机端用户）"`
	OperName      string      `json:"operName"      orm:"oper_name"      description:"操作人员"`
	DeptName      string      `json:"deptName"      orm:"dept_name"      description:"部门名称"`
	OperUrl       string      `json:"operUrl"       orm:"oper_url"       description:"请求URL"`
	OperIp        string      `json:"operIp"        orm:"oper_ip"        description:"主机地址"`
	OperLocation  string      `json:"operLocation"  orm:"oper_location"  description:"操作地点"`
	OperParam     string      `json:"operParam"     orm:"oper_param"     description:"请求参数"`
	JsonResult    string      `json:"jsonResult"    orm:"json_result"    description:"返回参数"`
	Status        int         `json:"status"        orm:"status"         description:"操作状态（0正常 1异常）"`
	ErrorMsg      string      `json:"errorMsg"      orm:"error_msg"      description:"错误消息"`
	OperTime      *gtime.Time `json:"operTime"      orm:"oper_time"      description:"操作时间"`
	CostTime      int64       `json:"costTime"      orm:"cost_time"      description:"消耗时间"`
}

type SysOperLogListParam struct {
	Title        string `json:"title"`
	BusinessType string `json:"businessType"`
	Method       string `json:"method"`
	OperName     string `json:"operName"` // 操作人员（模糊）
	OperIp       string `json:"operIp"`   // 操作 IP（模糊）
	Status       string `json:"status"`   // 操作状态（0正常 1异常）
	Start        string `json:"start"`    // 操作时间范围-开始
	End          string `json:"end"`      // 操作时间范围-结束
}

type SysOperLogDeleteParam struct {
	OperIds []int64 `json:"operIds"` // 日志主键
}

type SysOperLogDeleteModel struct {
	OperIds []int64 `json:"operIds"`
}

// SysOperLogExportParam 操作日志导出参数
type SysOperLogExportParam struct {
	*SysOperLogListParam
	request.PageInfo
}

// SysOperLogExportModel 操作日志导出模型，字段顺序即 Excel 列顺序
type SysOperLogExportModel struct {
	OperId        int64       `json:"operId"        description:"日志主键"`
	Title         string      `json:"title"         description:"模块标题"`
	BusinessType  int         `json:"businessType"  description:"业务类型"`
	Method        string      `json:"method"        description:"方法名称"`
	RequestMethod string      `json:"requestMethod" description:"请求方式"`
	OperatorType  int         `json:"operatorType"  description:"操作类别"`
	OperName      string      `json:"operName"      description:"操作人员"`
	DeptName      string      `json:"deptName"      description:"部门名称"`
	OperUrl       string      `json:"operUrl"       description:"请求URL"`
	OperIp        string      `json:"operIp"        description:"主机地址"`
	OperLocation  string      `json:"operLocation"  description:"操作地点"`
	OperParam     string      `json:"operParam"     description:"请求参数"`
	Status        int         `json:"status"        description:"操作状态（0正常 1异常）"`
	ErrorMsg      string      `json:"errorMsg"      description:"错误消息"`
	OperTime      *gtime.Time `json:"operTime"      description:"操作时间"`
	CostTime      int64       `json:"costTime"      description:"消耗时间"`
}

type SysOperLogAddParam struct {
	// OperId        int64       `json:"operId"        orm:"oper_id"        description:"日志主键"`
	TenantId      string      `json:"tenantId"      orm:"tenant_id"      description:"租户编号"`
	Title         string      `json:"title"         orm:"title"          description:"模块标题"`
	BusinessType  int         `json:"businessType"  orm:"business_type"  description:"业务类型（0其它 1新增 2修改 3删除）"`
	Method        string      `json:"method"        orm:"method"         description:"方法名称"`
	RequestMethod string      `json:"requestMethod" orm:"request_method" description:"请求方式"`
	OperatorType  int         `json:"operatorType"  orm:"operator_type"  description:"操作类别（0其它 1后台用户 2手机端用户）"`
	OperName      string      `json:"operName"      orm:"oper_name"      description:"操作人员"`
	DeptName      string      `json:"deptName"      orm:"dept_name"      description:"部门名称"`
	OperUrl       string      `json:"operUrl"       orm:"oper_url"       description:"请求URL"`
	OperIp        string      `json:"operIp"        orm:"oper_ip"        description:"主机地址"`
	OperLocation  string      `json:"operLocation"  orm:"oper_location"  description:"操作地点"`
	OperParam     string      `json:"operParam"     orm:"oper_param"     description:"请求参数"`
	JsonResult    string      `json:"jsonResult"    orm:"json_result"    description:"返回参数"`
	Status        int         `json:"status"        orm:"status"         description:"操作状态（0正常 1异常）"`
	ErrorMsg      string      `json:"errorMsg"      orm:"error_msg"      description:"错误消息"`
	OperTime      *gtime.Time `json:"operTime"      orm:"oper_time"      description:"操作时间"`
	CostTime      int64       `json:"costTime"      orm:"cost_time"      description:"消耗时间"`
}
