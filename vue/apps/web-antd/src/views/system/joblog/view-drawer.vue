<script setup lang="ts">
import type { SysJobLog } from '#/api/system/job-log';

import { useVbenDrawer } from '@vben/common-ui';

import { Description, useDescription } from '#/components/description';
import { viewSchema } from './model';

const [BasicDrawer, drawerApi] = useVbenDrawer({
  onOpenChange: handleOpenChange,
});

const [registerDescription, { setDescProps }] = useDescription({
  column: 1,
  schema: viewSchema,
});

function handleOpenChange(open: boolean) {
  if (!open) {
    return null;
  }
  const { record } = drawerApi.getData() as { record: SysJobLog };
  setDescProps({ data: record }, true);
}
</script>

<template>
  <BasicDrawer :footer="false" class="w-[600px]" title="查看任务执行日志">
    <Description @register="registerDescription"> </Description>
  </BasicDrawer>
</template>
