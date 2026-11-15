// Package v1
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package v1

import (
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/request"
	"xiuadmin/internal/model/response"

	"github.com/gogf/gf/v2/frame/g"
)

type GetOperLogListReq struct {
	g.Meta `path:"/oper-log/list" method:"get" tags:"系统-日志管理" summary:"操作日志列表" x-check-permission:"cpm:monitor:operlog:list"`
	model.SysOperLogListParam
	request.PageInfo
}

type GetOperLogListRes struct {
	Items []*model.SysOperLogListModel `json:"items"`
	response.PageResult
}

// 删除操作日志
type DeleteOperLogReq struct {
	g.Meta  `path:"/oper-log/delete" method:"post" tags:"系统-日志管理" summary:"删除操作日志" x-check-permission:"cpm:monitor:operlog:remove"`
	OperIds []int64 `json:"operIds" dc:"日志主键"`
}

type DeleteOperLogRes struct {
	OperIds []int64 `json:"operIds" dc:"日志主键"`
}

// 清空操作日志
type CleanOperLogReq struct {
	g.Meta `path:"/oper-log/clean" method:"post" tags:"系统-日志管理" summary:"清空操作日志" x-check-permission:"cpm:monitor:operlog:remove"`
}

type CleanOperLogRes struct{}

// 导出操作日志
type ExportOperLogReq struct {
	g.Meta `path:"/oper-log/export" method:"post" tags:"系统-日志管理" summary:"导出操作日志" x-check-permission:"cpm:monitor:operlog:export"`
	model.SysOperLogListParam
	request.PageInfo
}

type ExportOperLogRes struct {
	*model.SysOperLogExportModel
}
