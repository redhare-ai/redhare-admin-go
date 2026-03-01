<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';

import { Modal, notification } from 'ant-design-vue';

import { $t } from '#/locales';
import { type TenantDatabaseMapping, useTenantStore } from '#/stores';
import { assertPlatformAdmin } from '#/utils/platform-admin';

interface TenantDatabaseRow {
  dsn: string;
  revealDsn: boolean;
  tenantId: number;
  updatedAt?: string;
  updatedBy?: number;
}

const tenantStore = useTenantStore();

const loading = ref(false);
const saving = ref(false);
const editorOpen = ref(false);
const isCreate = ref(true);
const rows = ref<TenantDatabaseRow[]>([]);
const form = ref({
  tenantId: undefined as number | undefined,
  dsn: '',
});

const columns = computed(() => [
  {
    title: $t('page.tenant.database.tenantId'),
    dataIndex: 'tenantId',
    key: 'tenantId',
    width: 140,
  },
  {
    title: $t('page.tenant.database.dsn'),
    dataIndex: 'dsn',
    key: 'dsn',
  },
  {
    title: $t('ui.table.updatedAt'),
    dataIndex: 'updatedAt',
    key: 'updatedAt',
    width: 220,
  },
  {
    title: $t('page.tenant.database.updatedBy'),
    dataIndex: 'updatedBy',
    key: 'updatedBy',
    width: 140,
  },
  {
    title: $t('ui.table.action'),
    key: 'action',
    fixed: 'right',
    width: 240,
  },
]);

function normalizeMapping(item: TenantDatabaseMapping): TenantDatabaseRow {
  return {
    tenantId: Number(item?.tenantId ?? item?.tenant_id ?? 0),
    dsn: String(item?.dsn ?? ''),
    updatedAt: String(item?.updatedAt ?? item?.updated_at ?? ''),
    updatedBy: Number(item?.updatedBy ?? item?.updated_by ?? 0) || undefined,
    revealDsn: false,
  };
}

function formatDateTime(value?: string) {
  if (!value) {
    return '-';
  }
  return value;
}

function maskDSN(value: string): string {
  const dsn = String(value ?? '').trim();
  if (!dsn) {
    return '-';
  }
  if (dsn.length <= 12) {
    return '************';
  }
  return `${dsn.slice(0, 8)}...${dsn.slice(-6)}`;
}

function resetForm() {
  form.value.tenantId = undefined;
  form.value.dsn = '';
}

async function loadMappings() {
  loading.value = true;
  try {
    assertPlatformAdmin($t('menu.tenant.database'));
    const resp = await tenantStore.listTenantDatabases();
    rows.value = (resp?.items ?? [])
      .map(normalizeMapping)
      .filter((item) => item.tenantId > 0)
      .sort((a, b) => a.tenantId - b.tenantId);
  } catch (error) {
    rows.value = [];
    notification.error({
      message:
        error instanceof Error
          ? error.message
          : $t('page.tenant.database.permissionDenied'),
    });
  } finally {
    loading.value = false;
  }
}

function openCreateModal() {
  isCreate.value = true;
  resetForm();
  editorOpen.value = true;
}

function openEditModal(row: TenantDatabaseRow) {
  isCreate.value = false;
  form.value.tenantId = row.tenantId;
  form.value.dsn = row.dsn;
  editorOpen.value = true;
}

function toggleDSN(row: TenantDatabaseRow) {
  row.revealDsn = !row.revealDsn;
}

async function submitEdit() {
  if (!form.value.tenantId || form.value.tenantId <= 0) {
    notification.error({
      message: $t('page.tenant.database.tenantIdRequired'),
    });
    return;
  }
  if (!String(form.value.dsn ?? '').trim()) {
    notification.error({ message: $t('page.tenant.database.dsnRequired') });
    return;
  }

  try {
    saving.value = true;
    await tenantStore.upsertTenantDatabase(form.value.tenantId, form.value.dsn);
    notification.success({ message: $t('ui.notification.update_success') });
    editorOpen.value = false;
    await loadMappings();
  } catch {
    notification.error({ message: $t('ui.notification.update_failed') });
  } finally {
    saving.value = false;
  }
}

async function deleteMapping(row: TenantDatabaseRow) {
  Modal.confirm({
    title: $t('page.tenant.database.deleteConfirm'),
    async onOk() {
      try {
        await tenantStore.deleteTenantDatabase(row.tenantId);
        notification.success({ message: $t('ui.notification.delete_success') });
        await loadMappings();
      } catch {
        notification.error({ message: $t('ui.notification.delete_failed') });
      }
    },
  });
}

async function reloadResolver() {
  try {
    await tenantStore.reloadTenantDatabases();
    notification.success({ message: $t('page.tenant.database.reloadSuccess') });
  } catch {
    notification.error({ message: $t('page.tenant.database.reloadFailed') });
  }
}

onMounted(async () => {
  await loadMappings();
});
</script>

<template>
  <Page auto-content-height>
    <a-card :title="$t('menu.tenant.database')">
      <template #extra>
        <a-space>
          <a-button @click="loadMappings">
            {{ $t('ui.button.refresh') }}
          </a-button>
          <a-button @click="reloadResolver">
            {{ $t('page.tenant.database.reload') }}
          </a-button>
          <a-button type="primary" @click="openCreateModal">
            {{ $t('page.tenant.database.create') }}
          </a-button>
        </a-space>
      </template>

      <a-table
        row-key="tenantId"
        size="middle"
        :loading="loading"
        :columns="columns"
        :data-source="rows"
        :pagination="false"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'dsn'">
            <a-space>
              <span>{{
                record.revealDsn ? record.dsn : maskDSN(record.dsn)
              }}</span>
              <a-button size="small" type="link" @click="toggleDSN(record)">
                {{
                  record.revealDsn
                    ? $t('page.tenant.database.hideDsn')
                    : $t('page.tenant.database.showDsn')
                }}
              </a-button>
            </a-space>
          </template>
          <template v-else-if="column.key === 'updatedAt'">
            <span>{{ formatDateTime(record.updatedAt) }}</span>
          </template>
          <template v-else-if="column.key === 'updatedBy'">
            <span>{{ record.updatedBy || '-' }}</span>
          </template>
          <template v-else-if="column.key === 'action'">
            <a-space>
              <a-button type="link" @click="openEditModal(record)">
                {{ $t('page.tenant.database.update') }}
              </a-button>
              <a-button danger type="link" @click="deleteMapping(record)">
                {{ $t('page.tenant.database.delete') }}
              </a-button>
            </a-space>
          </template>
        </template>
      </a-table>
    </a-card>

    <a-modal
      v-model:open="editorOpen"
      :confirm-loading="saving"
      :title="
        isCreate
          ? $t('page.tenant.database.create')
          : $t('page.tenant.database.update')
      "
      @ok="submitEdit"
      @cancel="editorOpen = false"
    >
      <a-form layout="vertical">
        <a-form-item :label="$t('page.tenant.database.tenantId')">
          <a-input-number
            v-model:value="form.tenantId"
            :disabled="!isCreate"
            :min="1"
            :precision="0"
            style="width: 100%"
          />
        </a-form-item>
        <a-form-item :label="$t('page.tenant.database.dsn')">
          <a-textarea
            v-model:value="form.dsn"
            :auto-size="{ minRows: 4, maxRows: 8 }"
            :placeholder="$t('page.tenant.database.dsnPlaceholder')"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </Page>
</template>
