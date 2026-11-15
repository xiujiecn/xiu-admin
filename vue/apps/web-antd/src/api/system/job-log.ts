/**
 * @description 定时任务执行日志相关接口
 * @Link  https://github.com/xiujiecn/xiu-admin
 * @Copyright  Copyright (c) 2025 LiXiujie
 * @Author  Lxj <li@xiujie.cn>
 * @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
 * @date 2026-11-15
 */

import { requestClient } from '#/api/request';

export interface SysJobLogListReq {
  jobId?: number;
  jobName?: string;
  status?: string;
  start?: string;
  end?: string;
  page: number;
  pageSize: number;
}

export interface SysJobLog {
  jobLogId: number;
  tenantId: string;
  jobId: number;
  jobName: string;
  jobGroup: string;
  invokeTarget: string;
  jobParams: string;
  triggerType: number;
  status: number;
  exception: string;
  startTime: string;
  stopTime: string;
  costTime: number;
}

export interface SysJobLogListRes {
  items: SysJobLog[];
  total: number;
}

export interface SysJobLogDeleteReq {
  jobLogIds: number[];
}

export async function getSysJobLogListApi(params: SysJobLogListReq) {
  return requestClient.get<SysJobLogListRes>('/system/job/log/list', { params });
}

export async function deleteSysJobLogApi(params: SysJobLogDeleteReq) {
  return requestClient.post<SysJobLogDeleteReq>('/system/job/log/delete', {
    ...params,
  });
}

export async function cleanSysJobLogApi() {
  return requestClient.post('/system/job/log/clean');
}
