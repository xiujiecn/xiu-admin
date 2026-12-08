<script setup lang="ts">
import type { SysUserListData, SysUserResetPasswordParam } from '#/api/system/user';

import { useVbenModal, z } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';

import { message, Modal } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { resetSysUserPassword } from '#/api/system/user';
import { Description, useDescription } from '#/components/description';
import { useAuthStore } from '#/store';

const emit = defineEmits<{ reload: [] }>();
const authStore = useAuthStore();
const userStore = useUserStore();

const [BasicModal, modalApi] = useVbenModal({
  onCancel: handleCancel,
  onConfirm: handleSubmit,
  onOpenChange: handleOpenChange,
});

const [registerDescription, { setDescProps }] = useDescription({
  column: 1,
  schema: [
    {
      field: 'userId',
      label: '用户ID',
    },
    {
      field: 'userName',
      label: '用户名',
    },
    {
      field: 'nickName',
      label: '昵称',
    },
  ],
});

const [BasicForm, formApi] = useVbenForm({
  schema: [
    {
      component: 'Input',
      dependencies: {
        show: () => false,
        triggerFields: [''],
      },
      fieldName: 'userId',
      label: '用户ID',
      rules: 'required',
    },
    {
      component: 'InputPassword',
      componentProps: {
        placeholder: '请输入新的密码, 密码长度为5 - 20',
      },
      fieldName: 'password',
      label: '新的密码',
      rules: z
        .string()
        .min(5, { message: '密码长度为5 - 20' })
        .max(20, { message: '密码长度为5 - 20' }),
    },
  ],
  showDefaultActions: false,
  commonConfig: {
    labelWidth: 80,
  },
});

async function handleOpenChange(open: boolean) {
  if (!open) {
    return null;
  }
  const { record } = modalApi.getData() as { record: SysUserListData };
  setDescProps({ data: record }, true);
  await formApi.setValues({ userId: record.userId });
}

async function handleSubmit() {
  try {
    modalApi.setState({confirmLoading: true, loading: true});
    const { valid } = await formApi.validate();
    if (!valid) {
      return;
    }
    const data = await formApi.getValues();
    const targetUserId = Number(data.userId);
    const currentUserId = Number(userStore.userInfo?.id);
    await resetSysUserPassword(data as SysUserResetPasswordParam);
    emit('reload');
    handleCancel();

    if (currentUserId > 0 && targetUserId === currentUserId) {
      Modal.success({
        content: '密码已重置，当前登录状态已失效，请重新登录。',
        okText: '重新登录',
        title: '需要重新登录',
        onOk: () => authStore.logout(true),
      });
      return;
    }
    message.success('密码重置成功，该用户需要重新登录');
  } catch (error) {
    console.error(error);
  } finally {
    modalApi.setState({confirmLoading: false, loading: false});
  }
}

async function handleCancel() {
  modalApi.close();
  await formApi.resetForm();
}
</script>

<template>
  <BasicModal
    :close-on-click-modal="false"
    :fullscreen-button="false"
    title="重置密码"
  >
    <div class="flex flex-col gap-[12px]">
      <Description @register="registerDescription" />
      <BasicForm />
    </div>
  </BasicModal>
</template>
