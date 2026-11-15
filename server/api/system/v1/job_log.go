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

// 获取任务执行日志列表
type SysJobLogListReq struct {
	g.Meta `path:"/job/log/list" method:"get" tags:"系统-任务管理" summary:"获取任务执行日志列表" x-check-permission:"cpm:system:joblog:list"`
	model.SysJobLogListParam
	request.PageInfo
}

type SysJobLogListRes struct {
	Data []*model.SysJobLogListModel `json:"items" dc:"任务执行日志列表"`
	response.PageResult
}

// 删除任务执行日志
type SysJobLogDeleteReq struct {
	g.Meta `path:"/job/log/delete" method:"post" tags:"系统-任务管理" summary:"删除任务执行日志" x-check-permission:"cpm:system:joblog:remove"`
	JobLogIds []int64 `json:"jobLogIds" dc:"日志主键"`
}

type SysJobLogDeleteRes struct {
	JobLogIds []int64 `json:"jobLogIds" dc:"日志主键"`
}

// 清空任务执行日志
type SysJobLogCleanReq struct {
	g.Meta `path:"/job/log/clean" method:"post" tags:"系统-任务管理" summary:"清空任务执行日志" x-check-permission:"cpm:system:joblog:clean"`
}

type SysJobLogCleanRes struct{}
