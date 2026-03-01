import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it } from 'vitest';

import { useUserStore } from './user';

describe('useUserStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  it('returns correct userInfo', () => {
    const store = useUserStore();
    const userInfo: any = { name: 'Jane Doe', roles: [{ value: 'user' }] };
    store.setUserInfo(userInfo);
    expect(store.userInfo).toEqual(userInfo);
  });

  // 测试重置用户信息时的行为
  it('clears userInfo and userRoles when setting null userInfo', () => {
    const store = useUserStore();
    store.setUserInfo({
      roles: [{ roleName: 'User', value: 'user' }],
    } as any);
    expect(store.userInfo).not.toBeNull();
    expect(store.userRoles.length).toBeGreaterThan(0);

    store.setUserInfo(null as any);
    expect(store.userInfo).toBeNull();
    expect(store.userRoles).toEqual([]);
  });

  // 测试在没有用户角色时返回空数组
  it('returns an empty array for userRoles if not set', () => {
    const store = useUserStore();
    expect(store.userRoles).toEqual([]);
  });

  it('switches to an authorized tenant without reload by default', () => {
    const store = useUserStore();
    store.setAvailableTenants([
      { id: 1001, name: 'Tenant 1001' },
      { id: 1002, name: 'Tenant 1002' },
    ] as any);

    const changed = store.setActiveTenant(1002);
    expect(changed).toBe(true);
    expect(store.activeTenantId).toBe(1002);
    expect(store.tenantId).toBe(1002);
  });

  it('rejects switching to unauthorized tenant', () => {
    const store = useUserStore();
    store.setAvailableTenants([{ id: 1001, name: 'Tenant 1001' }] as any);

    const changed = store.setActiveTenant(2001);
    expect(changed).toBe(false);
    expect(store.activeTenantId).toBe(1001);
  });

  it('keeps explicit platform context when tenant list syncs', () => {
    const store = useUserStore();
    store.setPlatformContext();
    store.setUserInfo({
      id: 1,
      avatar: '',
      nickname: 'demo',
      realname: 'demo',
      tenantId: 1001,
      username: 'demo',
      roles: [],
    } as any);
    store.setAvailableTenants([
      { id: 1001, name: 'Tenant 1001' },
      { id: 1002, name: 'Tenant 1002' },
    ] as any);

    expect(store.activeTenantId).toBe(0);
    expect(store.tenantId).toBe(0);
  });

  it('defaults platform admin to platform context on first user info load', () => {
    const store = useUserStore();
    store.setUserInfo({
      id: 1,
      avatar: '',
      nickname: 'admin',
      realname: 'Platform Admin',
      tenantId: 1001,
      username: 'admin',
      roles: ['sys:platform_admin'],
    } as any);

    expect(store.activeTenantId).toBe(0);
    expect(store.tenantId).toBe(0);
  });

  it('normalizes persisted tenant id from string and keeps selected tenant', () => {
    const store = useUserStore();
    store.setAvailableTenants([
      { id: 1001, name: 'Tenant 1001' },
      { id: 1002, name: 'Tenant 1002' },
    ] as any);

    // Simulate persisted-state hydration that restores string values.
    (store as any).activeTenantId = '1002';
    store.setAvailableTenants([
      { id: 1001, name: 'Tenant 1001' },
      { id: 1002, name: 'Tenant 1002' },
    ] as any);

    expect(store.activeTenantId).toBe(1002);
    expect(store.tenantId).toBe(1002);
  });
});
