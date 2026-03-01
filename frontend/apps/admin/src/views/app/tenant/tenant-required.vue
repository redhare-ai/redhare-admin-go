<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';

import { Page } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';

import { notification } from 'ant-design-vue';

import { $t } from '#/locales';
import { useTenantStore } from '#/stores';
import { isPlatformAdmin } from '#/utils/platform-admin';

const userStore = useUserStore();
const tenantStore = useTenantStore();
const router = useRouter();

const loading = ref(false);
const hasTenant = computed(() => (userStore.availableTenants?.length ?? 0) > 0);

async function reloadTenants() {
  if (!isPlatformAdmin()) {
    return;
  }
  try {
    loading.value = true;
    const resp = await tenantStore.listTenant(
      undefined,
      { status: 'ON' },
      null,
      ['name'],
    );
    userStore.setAvailableTenants(resp?.items ?? []);
  } catch {
    notification.error({ message: $t('page.tenant.context.loadFailed') });
  } finally {
    loading.value = false;
  }
}

function gotoTenantList() {
  router.push('/tenant/members');
}

onMounted(async () => {
  if (!hasTenant.value) {
    await reloadTenants();
  }
});
</script>

<template>
  <Page auto-content-height>
    <a-card :title="$t('page.tenant.context.moduleName')" class="max-w-3xl">
      <a-space direction="vertical" size="large" style="width: 100%">
        <a-alert
          type="warning"
          show-icon
          :message="$t('page.tenant.context.title')"
          :description="$t('page.tenant.context.description')"
        />

        <a-alert
          v-if="hasTenant"
          type="info"
          show-icon
          :message="$t('page.tenant.context.hasTenantTitle')"
          :description="$t('page.tenant.context.hasTenantDescription')"
        />

        <a-alert
          v-else
          type="error"
          show-icon
          :message="$t('page.tenant.context.emptyTitle')"
          :description="$t('page.tenant.context.emptyDescription')"
        />

        <a-space>
          <a-button :loading="loading" @click="reloadTenants">
            {{ $t('ui.button.refresh') }}
          </a-button>
          <a-button type="primary" @click="gotoTenantList">
            {{ $t('page.tenant.context.gotoTenantList') }}
          </a-button>
        </a-space>
      </a-space>
    </a-card>
  </Page>
</template>
