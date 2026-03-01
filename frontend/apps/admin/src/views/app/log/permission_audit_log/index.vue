<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { Page, type VbenFormProps } from '@vben/common-ui';

import dayjs from 'dayjs';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import { type auditservicev1_PermissionAuditLog as PermissionAuditLog } from '#/generated/api/admin/service/v1';
import { $t } from '#/locales';
import {
  permissionAuditLogActionList,
  permissionAuditLogActionToColor,
  permissionAuditLogActionToName,
  usePermissionAuditLogStore,
} from '#/stores';

const permissionAuditLogStore = usePermissionAuditLogStore();

function toTimeRange(createdAt: unknown): {
  endTime?: string;
  startTime?: string;
} {
  if (!Array.isArray(createdAt) || createdAt.length !== 2) {
    return {};
  }
  return {
    startTime: dayjs(createdAt[0]).format('YYYY-MM-DD HH:mm:ss'),
    endTime: dayjs(createdAt[1]).format('YYYY-MM-DD HH:mm:ss'),
  };
}

function renderGeoLocation() {
  return '-';
}

function renderOperator(row: PermissionAuditLog) {
  if (row.operatorName) {
    return row.operatorName;
  }
  if (row.operatorId) {
    return String(row.operatorId);
  }
  return '-';
}

function renderTarget(row: PermissionAuditLog) {
  return row.targetName ?? row.targetId ?? '-';
}

const formOptions: VbenFormProps = {
  // 默认展开
  collapsed: false,
  // 控制表单是否显示折叠按钮
  showCollapseButton: false,
  // 按下回车时是否提交表单
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'targetType',
      label: $t('page.permissionAuditLog.targetType'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'operatorName',
      label: $t('page.permissionAuditLog.operatorName'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'action',
      label: $t('page.permissionAuditLog.action'),
      componentProps: {
        options: permissionAuditLogActionList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'ipAddress',
      label: $t('page.permissionAuditLog.ipAddress'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'RangePicker',
      fieldName: 'createdAt',
      label: $t('page.permissionAuditLog.createdAt'),
      componentProps: {
        showTime: true,
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<PermissionAuditLog> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    keyField: 'id',
  },
  stripe: true,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        console.log('query:', formValues);
        const { startTime, endTime } = toTimeRange(formValues.createdAt);

        return await permissionAuditLogStore.listPermissionAuditLog(
          {
            page: page.currentPage,
            pageSize: page.pageSize,
          },
          {
            targetType: formValues.targetType,
            action: formValues.action,
            ipAddress: formValues.ipAddress,
            created_at__gte: startTime,
            created_at__lte: endTime,
          },
          null,
          ['-created_at'],
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.permissionAuditLog.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
    },
    {
      title: $t('page.permissionAuditLog.action'),
      field: 'action',
      slots: { default: 'action' },
      width: 80,
    },
    { title: $t('page.permissionAuditLog.targetType'), field: 'targetType' },
    {
      title: $t('page.permissionAuditLog.targetName'),
      field: 'targetName',
      slots: { default: 'targetName' },
    },
    { title: $t('page.permissionAuditLog.reason'), field: 'reason' },
    {
      title: $t('page.permissionAuditLog.operatorName'),
      field: 'operatorName',
      slots: { default: 'operatorName' },
    },
    {
      title: $t('page.permissionAuditLog.geoLocation'),
      field: 'geoLocation',
      slots: { default: 'geoLocation' },
    },
    {
      title: $t('page.permissionAuditLog.ipAddress'),
      field: 'ipAddress',
      width: 140,
    },
  ],
};

const [Grid] = useVbenVxeGrid({ gridOptions, formOptions } as any);
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.log.permissionAuditLog')">
      <template #geoLocation>
        {{ renderGeoLocation() }}
      </template>
      <template #operatorName="{ row }">
        {{ renderOperator(row) }}
      </template>
      <template #targetName="{ row }">
        {{ renderTarget(row) }}
      </template>
      <template #action="{ row }">
        <a-tag :color="permissionAuditLogActionToColor(row.action)">
          {{ permissionAuditLogActionToName(row.action) }}
        </a-tag>
      </template>
    </Grid>
  </Page>
</template>
