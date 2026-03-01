import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useAccessStore, useUserStore } from '@vben/stores';

import {
  assertPlatformAdmin,
  isPlatformAdmin,
  isTenantDatabaseAdminPath,
} from './platform-admin';

vi.mock('#/locales', () => ({
  $t: (key: string) => key,
}));

describe('platform-admin utility', () => {
  beforeEach(() => {
    setActivePinia(createPinia());

    const accessStore = useAccessStore();
    const userStore = useUserStore();

    accessStore.$reset();
    userStore.$reset();
  });

  it('detects tenant database admin paths', () => {
    expect(isTenantDatabaseAdminPath('admin/v1/tenants/databases')).toBe(true);
    expect(isTenantDatabaseAdminPath('/admin/v1/tenants/databases')).toBe(true);
    expect(isTenantDatabaseAdminPath('admin/v1/tenants/databases:reload')).toBe(
      true,
    );
    expect(isTenantDatabaseAdminPath('admin/v1/tenants/1001/database')).toBe(
      true,
    );
    expect(isTenantDatabaseAdminPath('admin/v1/tenants/0/database')).toBe(true);
  });

  it('rejects non-tenant database admin paths', () => {
    expect(isTenantDatabaseAdminPath('admin/v1/tenants')).toBe(false);
    expect(isTenantDatabaseAdminPath('admin/v1/tenants/1001')).toBe(false);
    expect(isTenantDatabaseAdminPath('admin/v1/tenants/1001/databases')).toBe(
      false,
    );
    expect(isTenantDatabaseAdminPath('admin/v1/users')).toBe(false);
  });

  it('accepts platform admin via user role code', () => {
    const userStore = useUserStore();
    userStore.setUserInfo({
      avatar: '',
      id: 1,
      nickname: '',
      realname: '',
      roles: ['platform:admin'],
      tenantId: 1,
      username: 'platform-admin',
    });

    expect(isPlatformAdmin()).toBe(true);
    expect(() => assertPlatformAdmin()).not.toThrow();
  });

  it('accepts platform admin via access code', () => {
    const accessStore = useAccessStore();
    accessStore.setAccessCodes(['sys:platform_admin']);

    expect(isPlatformAdmin()).toBe(true);
    expect(() => assertPlatformAdmin('Tenant DB')).not.toThrow();
  });

  it('throws when current user is not platform admin', () => {
    const userStore = useUserStore();
    userStore.setUserInfo({
      avatar: '',
      id: 2,
      nickname: '',
      realname: '',
      roles: ['tenant:manager'],
      tenantId: 2,
      username: 'tenant-manager',
    });

    expect(isPlatformAdmin()).toBe(false);
    expect(() => assertPlatformAdmin()).toThrow(
      'page.tenant.database.permissionDenied',
    );
    expect(() => assertPlatformAdmin('Tenant DB')).toThrow(
      'Tenant DB: page.tenant.database.permissionDenied',
    );
  });
});
