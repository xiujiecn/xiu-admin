<!--
 * @description 定时任务执行日志页面
 * @Link  https://github.com/xiujiecn/xiu-admin
 * @Copyright  Copyright (c) 2025 LiXiujie
 * @Author  Lxj <li@xiujie.cn>
 * @License  https://github.com/xiujiecn/xiu-admin/blob/master/LICENSE
 * @date 2026-11-15
-->
<script lang="ts" setup>
import type { VbenFormProps } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { SysJobLog } from '#/api/system/job-log';

import { h, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { AccessControl } from '@vben/access';
import { getVxePopupContainer } from '@vben/utils';

import { Button, message, Modal, Popconfirm, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  cleanSysJobLogApi,
  deleteSysJobLogApi,
  getSysJobLogListApi,
} from '#/api/system/job-log';
import { getDictOptions } from '#/utils/dict';
import { DictEnum } from '@vben/constants';
import { renderDict } from '#/utils/render';

import viewDrawer from './view-drawer.vue';

const route = useRoute();
const router = useRouter();

// 支持从任务列表页跳转带入 jobId 过滤
const routeJobId = ref<number | undefined>(
  route.query.jobId ? Number(route.query.jobId) : undefined,
);

const formOptions: VbenFormProps = {
  // 默认展开
  collapsed: false,
  fieldMappingTime: [['date', ['start', 'end']]],
  schema: [
    {
      component: 'Input',
      fieldName: 'jobName',
      label: '任务名称',
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        options: getDictOptions(DictEnum.SYS_COMMON_STATUS),
        placeholder: '请选择',
      },
      fieldName: 'status',
      label: '执行状态',
    },
    {
      component: 'RangePicker',
      componentProps: {
        format: 'YYYY-MM-DD',
        valueFormat: 'YYYY-MM-DD',
      },
      fieldName: 'date',
      label: '开始时间',
    },
  ],
  // 控制表单是否显示折叠按钮
  showCollapseButton: true,
  // 是否在字段值改变时提交表单
  submitOnChange: true,
  // 按下回车时是否提交表单
  submitOnEnter: false,
};

const gridOptions: VxeTableGridOptions<SysJobLog> = {
  checkboxConfig: {
    highlight: true,
  },
  columns: [
    { align: 'left', type: 'checkbox', width: 40 },
    { field: 'jobLogId', title: 'ID' },
    { field: 'jobName', title: '任务名称' },
    {
      field: 'jobGroup',
      title: '任务分组',
      slots: {
        default: ({ row }) => {
          let found = renderDict(row.jobGroup, DictEnum.SYS_JOB_GROUP);
          if (found) {
            return found;
          }
          return row.jobGroup;
        },
      },
    },
    { field: 'invokeTarget', title: '调用目标' },
    {
      field: 'triggerType',
      title: '触发方式',
      width: 100,
      slots: { default: 'triggerType' },
    },
    {
      field: 'status',
      title: '执行状态',
      width: 100,
      slots: { default: 'status' },
    },
    { field: 'startTime', title: '开始时间', width: 160 },
    {
      field: 'costTime',
      title: '耗时',
      width: 100,
      slots: { default: 'costTime' },
    },
    { title: '操作', width: 120, slots: { default: 'action' } },
  ],
  height: 'auto',
  keepSource: true,
  pagerConfig: {},
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await getSysJobLogListApi({
          page: page.currentPage,
          pageSize: page.pageSize,
          jobId: routeJobId.value,
          ...formValues,
        });
      },
    },
  },
  toolbarConfig: {
    custom: true,
    refresh: true,
    resizable: true,
    search: true,
    zoom: true,
  },
};

const [Grid, gridApi] = useVbenVxeGrid({
  formOptions,
  gridOptions,
});

// 路由复用组件时同步 jobId 条件，避免从任务 A 跳到任务 B 后仍显示旧结果。
watch(
  () => route.query.jobId,
  (jobId) => {
    routeJobId.value = jobId ? Number(jobId) : undefined;
    gridApi.query();
  },
);

// 移除 URL 中的任务筛选条件，watch 会触发刷新。
function clearJobId() {
  const query = { ...route.query };
  delete query.jobId;
  router.replace({ path: route.path, query });
}

const [ViewDrawer, drawerApi] = useVbenDrawer({
  connectedComponent: viewDrawer,
});

function handlePreview(record: SysJobLog) {
  drawerApi.setData({ record });
  drawerApi.open();
}

async function handleRefresh() {
  await gridApi.query();
}

async function handleDelete(row: SysJobLog) {
  await deleteSysJobLogApi({ jobLogIds: [row.jobLogId] });
  message.success('删除成功');
  await handleRefresh();
}

function handleMultiDelete() {
  const rows = gridApi.grid.getCheckboxRecords();
  const ids = rows.map((row: SysJobLog) => row.jobLogId);
  Modal.confirm({
    title: '提示',
    okType: 'danger',
    content: `确认删除选中的${ids.length}条记录吗？`,
    onOk: async () => {
      await deleteSysJobLogApi({ jobLogIds: ids });
      message.success('删除成功');
      await handleRefresh();
    },
  });
}

function handleClean() {
  Modal.confirm({
    title: '清空全部任务日志',
    okType: 'danger',
    okText: '清空全部',
    cancelText: '取消',
    content:
      '将清空当前租户的全部任务执行日志，不受当前任务、执行状态和时间筛选限制，且删除后不可恢复。确认继续？',
    onOk: async () => {
      await cleanSysJobLogApi();
      message.success('已清空全部任务日志');
      await handleRefresh();
    },
  });
}
</script>

<template>
  <Page auto-content-height>
    <Grid table-title="任务执行日志列表">
      <template #toolbar-tools>
        <Tag v-if="routeJobId" class="mr-2" closable color="blue" @close="clearJobId">
          任务ID：{{ routeJobId }}
        </Tag>
        <Button class="mr-2 flex items-center" type="primary" danger :disabled="false" @click="handleClean" v-access:code="'cpm:system:joblog:clean'">清空</Button>
        <Button class="mr-2 flex items-center" type="primary" danger @click="handleMultiDelete" v-access:code="'cpm:system:joblog:remove'">删除</Button>
      </template>

      <template #triggerType="{ row }">
        <Tag>{{ row.triggerType == 2 ? '手动执行' : '调度触发' }}</Tag>
      </template>
      <template #status="{ row }">
        <Tag :color="row.status == 0 ? 'green' : 'red'">
          {{ row.status == 0 ? '成功' : '失败' }}
        </Tag>
      </template>
      <template #costTime="{ row }">
        {{ row.costTime }} ms
      </template>
      <template #action="{ row }">
        <div class="flex items-center">
          <Button class="mr-2 border-none p-0" :block="false" type="link" @click="handlePreview(row)" v-access:code="'cpm:system:joblog:query'">查看</Button>
          <AccessControl :codes="['cpm:system:joblog:remove']" type="code">
            <Popconfirm :get-popup-container="getVxePopupContainer" placement="left" title="确定删除吗？"
              @confirm="handleDelete(row)">
              <Button class="mr-2 border-none p-0" :block="false" type="link" danger>删除</Button>
            </Popconfirm>
          </AccessControl>
        </div>
      </template>
    </Grid>
    <ViewDrawer />
  </Page>
</template>
