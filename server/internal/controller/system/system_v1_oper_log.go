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

func (c *ControllerV1) GetOperLogList(ctx context.Context, req *v1.GetOperLogListReq) (res *v1.GetOperLogListRes, err error) {
	items, total, err := service.SysOperLog().GetOperLogList(ctx, &req.SysOperLogListParam, &req.PageInfo)
	if err != nil {
		return nil, err
	}

	return &v1.GetOperLogListRes{
		Items: items,
		PageResult: response.PageResult{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	}, nil
}

func (c *ControllerV1) DeleteOperLog(ctx context.Context, req *v1.DeleteOperLogReq) (res *v1.DeleteOperLogRes, err error) {
	if len(req.OperIds) == 0 {
		return nil, gerror.NewCode(gcode.CodeMissingParameter, "参数不能为空")
	}

	_, err = service.SysOperLog().Delete(ctx, &model.SysOperLogDeleteParam{OperIds: req.OperIds})
	if err != nil {
		return nil, err
	}

	return &v1.DeleteOperLogRes{
		OperIds: req.OperIds,
	}, nil
}

func (c *ControllerV1) CleanOperLog(ctx context.Context, req *v1.CleanOperLogReq) (res *v1.CleanOperLogRes, err error) {
	err = service.SysOperLog().Clean(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.CleanOperLogRes{}, nil
}

func (c *ControllerV1) ExportOperLog(ctx context.Context, req *v1.ExportOperLogReq) (res *v1.ExportOperLogRes, err error) {
	param := &model.SysOperLogExportParam{
		SysOperLogListParam: &req.SysOperLogListParam,
		PageInfo:            req.PageInfo,
	}
	_, err = service.SysOperLog().Export(ctx, param)
	if err != nil {
		return nil, err
	}
	return &v1.ExportOperLogRes{}, nil
}
