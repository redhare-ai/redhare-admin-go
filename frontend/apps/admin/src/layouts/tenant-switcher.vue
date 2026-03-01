<script lang="ts" setup>
import { computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import { useTabbarStore, useUserStore } from '@vben/stores';
import { LucideBuilding } from '@vben/icons';
import { Dropdown, Menu, MenuItem, type MenuProps } from 'ant-design-vue';

import { $t } from '#/locales';
import { useTenantStore } from '#/stores';
import { isPlatformAdmin } from '#/utils/platform-admin';
import { requestClient } from '#/utils/request';

const userStore = useUserStore();
const tabbarStore = useTabbarStore();
const tenantStore = useTenantStore();
const route = useRoute();
const router = useRouter();

const tenants = computed(() => userStore.availableTenants || []);
const activeTenantId = computed(() => userStore.activeTenantId);
const canUsePlatformContext = computed(() => isPlatformAdmin());
const hasDropdownOptions = computed(
  () => canUsePlatformContext.value || tenants.value.length > 1,
);

function toTenantId(tenant: any): number {
  const value = tenant?.tenantId ?? tenant?.tenant_id ?? tenant?.id ?? 0;
  return Number(value) || 0;
}

function toTenantName(tenant: any): string {
  const resolved =
    tenant?.tenantName ?? tenant?.tenant_name ?? tenant?.name ?? tenant?.code;
  if (resolved && String(resolved).trim() !== '') {
    return String(resolved);
  }
  const tenantId = toTenantId(tenant);
  return tenantId > 0 ? `Tenant #${tenantId}` : '';
}

const activeTenantName = computed(() => {
  if (canUsePlatformContext.value && Number(activeTenantId.value ?? 0) === 0) {
    return $t('page.tenant.context.platformOption');
  }
  const active = tenants.value.find(
    (tenant) => toTenantId(tenant) === activeTenantId.value,
  );
  return toTenantName(active) || $t('page.tenant.context.selectTenant');
});

async function fetchTenants() {
  try {
    if (isPlatformAdmin()) {
      const resp = await tenantStore.listTenant(
        undefined,
        { status: 'ON' },
        null,
        ['name'],
      );
      userStore.setAvailableTenants(resp?.items ?? []);
      return;
    }

    const resp = (await requestClient.request('admin/v1/me/tenants', {
      method: 'GET',
    })) as { items?: any[] };
    userStore.setAvailableTenants(resp?.items ?? []);
  } catch (error) {
    console.error('Failed to fetch tenants:', error);
    userStore.setAvailableTenants([]);
  }
}

async function syncRouteAfterSwitch() {
  const requiresTenantContext = route.matched.some(
    (record) => record.meta?.requiresTenantContext,
  );
  const hasTenantContext = Number(userStore.tenantId ?? 0) > 0;

  if (requiresTenantContext && !hasTenantContext) {
    await router.replace({
      path: '/tenant/required',
      query: { redirect: encodeURIComponent(route.fullPath) },
    });
    return;
  }

  if (route.path === '/tenant/required' && hasTenantContext) {
    const rawRedirect = route.query.redirect as string | undefined;
    if (rawRedirect) {
      await router.replace(decodeURIComponent(rawRedirect));
      return;
    }
    await router.replace(userStore.userInfo?.homePath || '/');
  }
}

async function resetTabsAndGotoAnalytics() {
  await tabbarStore.closeAllTabs(router);
  if (router.currentRoute.value.path !== '/analytics') {
    await router.replace('/analytics');
  }
}

const handleMenuClick: MenuProps['onClick'] = async ({ key }) => {
  if (key === 'platform') {
    if (!canUsePlatformContext.value) {
      return;
    }
    userStore.setPlatformContext({ reload: false });
    await syncRouteAfterSwitch();
    await resetTabsAndGotoAnalytics();
    return;
  }

  const keyStr = String(key);
  if (!keyStr.startsWith('tenant:')) {
    return;
  }

  const tenantId = Number(keyStr.slice('tenant:'.length));
  if (!Number.isFinite(tenantId) || tenantId <= 0) {
    return;
  }

  if (tenantId !== activeTenantId.value) {
    userStore.setActiveTenant(tenantId, { reload: false });
    await syncRouteAfterSwitch();
    await resetTabsAndGotoAnalytics();
  }
};

onMounted(() => {
  fetchTenants();
});
</script>

<template>
  <div
    v-if="hasDropdownOptions"
    class="flex-center cursor-pointer px-3 transition-all hover:bg-accent"
  >
    <Dropdown :trigger="['click']">
      <div class="flex items-center gap-2">
        <LucideBuilding class="size-4" />
        <span class="text-sm font-medium">{{ activeTenantName }}</span>
      </div>
      <template #overlay>
        <Menu @click="handleMenuClick">
          <MenuItem v-if="canUsePlatformContext" key="platform">
            <div
              class="flex items-center gap-2"
              :class="{
                'font-bold text-primary': Number(activeTenantId ?? 0) === 0,
              }"
            >
              <span>{{ $t('page.tenant.context.platformOption') }}</span>
            </div>
          </MenuItem>
          <MenuItem v-for="tenant in tenants" :key="`tenant:${toTenantId(tenant)}`">
            <div
              class="flex items-center gap-2"
              :class="{
                'font-bold text-primary': toTenantId(tenant) === activeTenantId,
              }"
            >
              <span>{{ toTenantName(tenant) }}</span>
            </div>
          </MenuItem>
        </Menu>
      </template>
    </Dropdown>
  </div>
  <div
    v-else-if="tenants.length === 1"
    class="flex-center flex items-center gap-2 px-3 text-sm text-muted-foreground opacity-70"
  >
    <LucideBuilding class="size-4" />
    <span>{{ activeTenantName }}</span>
  </div>
</template>

<style scoped>
.flex-center {
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
