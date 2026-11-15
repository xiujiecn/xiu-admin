// package system
// @Link  https://github.com/xiujiecn/xiu-admin
// @Copyright  Copyright (c) 2025 LiXiujie
// @Author  Lxj <li@xiujie.cn>
// @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
package system

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "xiuadmin/api/system/v1"
	"xiuadmin/internal/model"
	"xiuadmin/internal/model/response"
	"xiuadmin/internal/service"
)

func (c *ControllerV1) SysJobLogList(ctx context.Context, req *v1.SysJobLogListReq) (res *v1.SysJobLogListRes, err error) {
	data, total, err := service.SysJobLog().List(ctx, &req.SysJobLogListParam, &req.PageInfo)
	if err != nil {
		return nil, err
	}

	return &v1.SysJobLogListRes{
		Data: data,
		PageResult: response.PageResult{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	}, nil
}

func (c *ControllerV1) SysJobLogDelete(ctx context.Context, req *v1.SysJobLogDeleteReq) (res *v1.SysJobLogDeleteRes, err error) {
	if len(req.JobLogIds) == 0 {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "参数不能为空")
	}

	_, err = service.SysJobLog().Delete(ctx, &model.SysJobLogDeleteParam{JobLogIds: req.JobLogIds})
	if err != nil {
		return nil, err
	}

	return &v1.SysJobLogDeleteRes{
		JobLogIds: req.JobLogIds,
	}, nil
}

func (c *ControllerV1) SysJobLogClean(ctx context.Context, req *v1.SysJobLogCleanReq) (res *v1.SysJobLogCleanRes, err error) {
	err = service.SysJobLog().Clean(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.SysJobLogCleanRes{}, nil
}
