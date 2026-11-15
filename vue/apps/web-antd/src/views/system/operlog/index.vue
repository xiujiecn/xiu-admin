
<script lang="ts" setup>
import type { VbenFormProps } from '#/adapter/form';
import type { VxeTableGridOptions } from '#/adapter/vxe-table';
import type { SysOperLog } from '#/api/system/oper-log';
import { Page, useVbenDrawer } from '@vben/common-ui';
import { AccessControl } from '@vben/access';
import { getVxePopupContainer } from '@vben/utils';

import { Button, message, Modal, Popconfirm, Tag } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  cleanSysOperLogApi,
  deleteSysOperLogApi,
  getSysOperLogExportApi,
  getSysOperLogList,
} from '#/api/system/oper-log';
import { commonDownloadExcel } from '#/utils/file/download';
import { getDictOptions } from '#/utils/dict';
import { DictEnum } from '@vben/constants';
import { renderDict } from '#/utils/render';

import viewDrawer from './view-drawer.vue';

const formOptions: VbenFormProps = {
  // 默认展开
  collapsed: false,
  fieldMappingTime: [['date', ['start', 'end']]],
  schema: [
    {
      component: 'Input',
      fieldName: 'title',
      label: '系统模块',
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        options: getDictOptions(DictEnum.SYS_OPER_TYPE),
        placeholder: '请选择',
      },
      fieldName: 'businessType',
      label: '业务类型',
    },
    {
      component: 'Input',
      fieldName: 'operName',
      label: '操作人员',
    },
    {
      component: 'Input',
      fieldName: 'operIp',
      label: 'IP地址',
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        options: getDictOptions(DictEnum.SYS_COMMON_STATUS),
        placeholder: '请选择',
      },
      fieldName: 'status',
      label: '操作状态',
    },
    {
      component: 'RangePicker',
      componentProps: {
        format: 'YYYY-MM-DD',
        valueFormat: 'YYYY-MM-DD',
      },
      fieldName: 'date',
      label: '操作时间',
    },
  ],
  // 控制表单是否显示折叠按钮
  showCollapseButton: true,
  // 是否在字段值改变时提交表单
  submitOnChange: true,
  // 按下回车时是否提交表单
  submitOnEnter: false,
};

const gridOptions: VxeTableGridOptions<SysOperLog> = {
  checkboxConfig: {
    highlight: true,
  },
  columns: [
    { type: 'checkbox', width: 40 },
    { field: 'operId', title: 'ID' },
    { field: 'title', title: '系统模块' },
    {
      field: 'businessType',
      title: '业务类型',
      slots: {
        default: ({ row }) => {
          let found = renderDict(row.businessType, DictEnum.SYS_OPER_TYPE);
          if (found) {
            return found;
          }
          return '其他';
        },
      },
    },
    { field: 'method', title: '操作' },
    { field: 'operName', title: '操作人员' },
    { field: 'deptName', title: '部门名称' },
    { field: 'operIp', title: 'IP地址' },
    { field: 'operLocation', title: 'IP信息' },
    { field: 'status', title: '操作状态', slots: { default: 'status' } },
    { field: 'operTime', title: '操作时间' },
    { field: 'costTime', title: '操作耗时', slots: { default: 'costTime' } },
    { title: '操作', width: 100, slots: { default: 'action' } },
  ],
  height: 'auto',
  keepSource: true,
  pagerConfig: {},
  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await getSysOperLogList({
          page: page.currentPage,
          pageSize: page.pageSize,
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

const [ViewDrawer, drawerApi] = useVbenDrawer({
  connectedComponent: viewDrawer,
});

function handlePreview(record: SysOperLog) {
  drawerApi.setData({ record });
  drawerApi.open();
}

async function handleRefresh() {
  await gridApi.query();
}

async function handleDelete(row: SysOperLog) {
  await deleteSysOperLogApi({ operIds: [row.operId] });
  message.success('删除成功');
  await handleRefresh();
}

function handleMultiDelete() {
  const rows = gridApi.grid.getCheckboxRecords();
  const ids = rows.map((row: SysOperLog) => row.operId);
  Modal.confirm({
    title: '提示',
    okType: 'danger',
    content: `确认删除选中的${ids.length}条记录吗？`,
    onOk: async () => {
      await deleteSysOperLogApi({ operIds: ids });
      message.success('删除成功');
      await handleRefresh();
    },
  });
}

async function handleClean() {
  await cleanSysOperLogApi();
  message.success('清空成功');
  await handleRefresh();
}

async function handleExport() {
  const formValues = gridApi.formApi.form.values;
  commonDownloadExcel(getSysOperLogExportApi, '操作日志列表', {
    ...formValues,
    page: 1,
    pageSize: 10000,
  });
}
</script>

<template>
  <Page auto-content-height>
    <Grid table-title="操作日志列表">
      <template #toolbar-tools>
        <Button class="mr-2 flex items-center" type="primary" danger @click="handleClean" v-access:code="'cpm:monitor:operlog:remove'">清空</Button>
        <Button class="mr-2 flex items-center" type="primary" danger @click="handleMultiDelete" v-access:code="'cpm:monitor:operlog:remove'">删除</Button>
        <Button class="mr-2 flex items-center" type="primary" @click="handleExport" v-access:code="'cpm:monitor:operlog:export'">导出</Button>
      </template>

      <template #status="{ row }">
        <Tag :color="row.status == 0 ? 'green' : 'red'">
          {{ row.status == 0 ? '正常' : '异常' }}
        </Tag>
      </template>
      <template #costTime="{ row }">
        {{ row.costTime }} ms
      </template>
      <template #action="{ row }">
        <div class="flex items-center">
          <Button class="mr-2 border-none p-0" :block="false" type="link" @click="handlePreview(row)" v-access:code="'cpm:monitor:operlog:query'">查看</Button>
          <AccessControl :codes="['cpm:monitor:operlog:remove']" type="code">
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
