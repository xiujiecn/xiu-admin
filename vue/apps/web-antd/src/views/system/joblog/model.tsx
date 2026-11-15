import type { DescItem } from '#/components/description';

import { Tag } from 'ant-design-vue';

import { renderDict } from '#/utils/render';
import { DictEnum } from '@vben/constants';

export const viewSchema: DescItem[] = [
  {
    field: 'jobLogId',
    label: '日志编号',
  },
  {
    field: 'status',
    label: '执行状态',
    render(value) {
      return renderDict(value, DictEnum.SYS_COMMON_STATUS);
    },
  },
  {
    field: 'jobName',
    label: '任务名称',
    render(_, data) {
      return (
        <div class="flex items-center">
          <Tag>{data.jobName}</Tag>
          {data.jobGroup}
        </div>
      );
    },
  },
  {
    field: 'triggerType',
    label: '触发方式',
    render(value) {
      return <Tag>{Number(value) === 2 ? '手动执行' : '调度触发'}</Tag>;
    },
  },
  {
    field: 'invokeTarget',
    label: '调用目标',
  },
  {
    field: 'jobParams',
    label: '任务参数',
    show: (data) => data && data.jobParams !== '',
  },
  {
    field: 'exception',
    label: '异常信息',
    render(value) {
      return <span class="font-bold text-red-600">{value}</span>;
    },
    show: (data) => {
      return data && data.exception !== '';
    },
  },
  {
    field: 'startTime',
    label: '开始时间',
  },
  {
    field: 'stopTime',
    label: '结束时间',
  },
  {
    field: 'costTime',
    label: '耗时',
    render(value) {
      return <span>{value} ms</span>;
    },
  },
];
