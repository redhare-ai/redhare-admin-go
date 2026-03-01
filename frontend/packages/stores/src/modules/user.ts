import { computed, ref } from 'vue';

import { acceptHMRUpdate, defineStore } from 'pinia';

interface BasicUserInfo {
  [key: string]: any;

  /**
   * 头像
   */
  avatar: string;
  /**
   * 用户id
   */
  id: number;

  /**
   * 用户昵称
   */
  nickname: string;
  /**
   * 用户实名
   */
  realname: string;
  /**
   * 用户角色
   */
  roles?: string[];
  /**
   * 租户id
   */
  tenantId: number;
  /**
   * 用户名
   */
  username: string;
}

export type AccessState = {
  userInfo: BasicUserInfo | null;
  userRoles: string[];
};

/**
 * @zh_CN 用户信息相关
 */
export const useUserStore = defineStore(
  'core-user',
  () => {
    const userInfo = ref<AccessState['userInfo']>(null);
    const userRoles = ref<AccessState['userRoles']>([]);
    // activeTenantId:
    // - null: not initialized yet
    // - 0: explicit platform context (no tenant header)
    // - >0: active tenant context
    const activeTenantId = ref<null | number>(null);
    const availableTenants = ref<any[]>([]);
    const platformAdminCodes = new Set([
      'platform:admin',
      'super_admin',
      'sys:platform_admin',
    ]);

    function normalizeTenantId(tenant: any): null | number {
      const value = tenant?.tenantId ?? tenant?.tenant_id ?? tenant?.id;
      const tenantId = Number(value);
      if (!Number.isFinite(tenantId) || tenantId <= 0) {
        return null;
      }
      return tenantId;
    }

    function normalizeActiveTenantId(value: unknown): null | number {
      if (value === null || value === undefined || value === '') {
        return null;
      }
      const tenantId = Number(value);
      if (!Number.isFinite(tenantId) || tenantId < 0) {
        return null;
      }
      return tenantId;
    }

    function hasTenantAccess(tenantId: number): boolean {
      return availableTenants.value.some(
        (tenant) => normalizeTenantId(tenant) === tenantId,
      );
    }

    function isPlatformAdminInfo(info: BasicUserInfo | null): boolean {
      const roles = info?.roles ?? [];
      return roles.some((role) => platformAdminCodes.has(String(role)));
    }

    function isPlatformAdminUser(): boolean {
      return isPlatformAdminInfo(userInfo.value);
    }

    function syncActiveTenant() {
      const current = normalizeActiveTenantId(activeTenantId.value);
      if (current !== activeTenantId.value) {
        activeTenantId.value = current;
      }
      if (current === 0) {
        return;
      }
      if (
        current !== null &&
        current !== undefined &&
        current > 0 &&
        hasTenantAccess(current)
      ) {
        return;
      }

      const userDefaultTenantId = Number(userInfo.value?.tenantId ?? 0);
      if (userDefaultTenantId > 0 && hasTenantAccess(userDefaultTenantId)) {
        activeTenantId.value = userDefaultTenantId;
        return;
      }

      if (isPlatformAdminUser()) {
        activeTenantId.value = 0;
        return;
      }

      const firstAvailable = availableTenants.value
        .map((tenant) => normalizeTenantId(tenant))
        .find((tenantId) => tenantId !== null);
      activeTenantId.value = firstAvailable ?? null;
    }

    function setUserInfo(info: BasicUserInfo | null) {
      userInfo.value = info;
      setUserRoles(info?.roles ?? []);
      if (
        (activeTenantId.value === null || activeTenantId.value === undefined) &&
        info?.tenantId
      ) {
        activeTenantId.value = isPlatformAdminInfo(info) ? 0 : info.tenantId;
      } else if (
        activeTenantId.value === null ||
        activeTenantId.value === undefined
      ) {
        if (isPlatformAdminInfo(info)) {
          activeTenantId.value = 0;
        }
      }
      // Tenant list is loaded asynchronously after user info.
      // Avoid resetting an already-selected tenant before memberships arrive.
      if (availableTenants.value.length > 0) {
        syncActiveTenant();
      }
    }

    function setUserRoles(roles: string[]) {
      userRoles.value = roles;
    }

    function setAvailableTenants(tenants: any[]) {
      availableTenants.value = Array.isArray(tenants) ? tenants : [];
      syncActiveTenant();
    }

    function setActiveTenant(
      tenantId: number,
      options: { reload?: boolean } = {},
    ) {
      const normalizedTenantId = normalizeActiveTenantId(tenantId);
      if (!normalizedTenantId || normalizedTenantId <= 0) {
        return false;
      }
      if (!hasTenantAccess(normalizedTenantId)) {
        return false;
      }
      if (Number(activeTenantId.value ?? 0) === normalizedTenantId) {
        return true;
      }
      activeTenantId.value = normalizedTenantId;
      if (options.reload === true) {
        window.location.reload();
      }
      return true;
    }

    function setPlatformContext(options: { reload?: boolean } = {}) {
      if (activeTenantId.value === 0) {
        return true;
      }
      activeTenantId.value = 0;
      if (options.reload === true) {
        window.location.reload();
      }
      return true;
    }

    const tenantId = computed(
      () => {
        const current = normalizeActiveTenantId(activeTenantId.value);
        if (current !== null) {
          return current;
        }
        const userDefaultTenantId = Number(userInfo.value?.tenantId ?? 0);
        if (!Number.isFinite(userDefaultTenantId) || userDefaultTenantId <= 0) {
          return null;
        }
        return userDefaultTenantId;
      },
    );

    const isLoggedIn = computed(() => userInfo.value !== null);

    /**
     * @zh_CN 判断当前用户是否为租户用户
     */
    function isTenantUser(): boolean {
      return (
        tenantId.value !== null &&
        tenantId.value !== undefined &&
        tenantId.value > 0
      );
    }

    function $reset() {
      userInfo.value = null;
      userRoles.value = [];
      activeTenantId.value = null;
      availableTenants.value = [];
    }

    return {
      $reset,
      activeTenantId,
      availableTenants,
      isLoggedIn,
      isTenantUser,
      hasTenantAccess,
      setActiveTenant,
      setAvailableTenants,
      setPlatformContext,
      setUserInfo,
      setUserRoles,
      tenantId,
      userInfo,
      userRoles,
    };
  },
  {
    persist: {
      pick: ['activeTenantId'],
    },
  },
);

// 解决热更新问题
const hot = import.meta.hot;
if (hot) {
  hot.accept(acceptHMRUpdate(useUserStore, hot));
}
