/**
 * @description 操作日志相关接口
 * @Link  https://github.com/xiujiecn/xiu-admin
 * @Copyright  Copyright (c) 2025 LiXiujie
 * @Author  Lxj <li@xiujie.cn>
 * @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
 * @date 2024-03-21
 */

import { requestClient } from '#/api/request';

export interface SysOperLogListReq {
    operIp: string;
  businessType: string;
  method: string;
}

export interface SysOperLog {
    operId: number;
    tenantId: string;
    title: string;
    businessType: number;
    method: string;
    requestMethod: string;
    operatorType: number;
    operName: string;
    deptName: string;
    operUrl: string;
    operIp: string;
    operLocation: string;
    operParam: string;
    jsonResult: string;
    status: number;
    errorMsg: string;
    operTime: string;
    costTime: number;
}

export interface SysOperLogListRes {
  items: SysOperLog[];
  total: number;
}

export async function getSysOperLogList(params: SysOperLogListReq) {
    return requestClient.get<SysOperLogListRes>('/system/oper-log/list', { params });
}

export interface SysOperLogDeleteReq {
    operIds: number[];
}

export async function deleteSysOperLogApi(params: SysOperLogDeleteReq) {
    return requestClient.post<SysOperLogDeleteReq>('/system/oper-log/delete', { ...params });
}

export async function cleanSysOperLogApi() {
    return requestClient.post('/system/oper-log/clean');
}

export interface SysOperLogExportReq {
    title?: string;
    businessType?: string;
    method?: string;
    operName?: string;
    operIp?: string;
    status?: string;
    start?: string;
    end?: string;
    page: number;
    pageSize: number;
}

export async function getSysOperLogExportApi(params: SysOperLogExportReq) {
    return requestClient.post<Blob>('/system/oper-log/export', { ...params }, {
        headers: { 'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8' },
        responseType: 'blob',
    });
}