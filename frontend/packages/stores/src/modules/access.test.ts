import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it } from 'vitest';

import { hybridAccessStorage, useAccessStore } from './access';

describe('useAccessStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    localStorage.clear();
    sessionStorage.clear();
  });

  it('updates accessMenus state', () => {
    const store = useAccessStore();
    expect(store.accessMenus).toEqual([]);
    store.setAccessMenus([{ name: 'Dashboard', path: '/dashboard' }]);
    expect(store.accessMenus).toEqual([
      { name: 'Dashboard', path: '/dashboard' },
    ]);
  });

  it('updates accessToken state correctly', () => {
    const store = useAccessStore();
    expect(store.accessToken).toBeNull(); // 初始状态
    store.setAccessToken('abc123');
    expect(store.accessToken).toBe('abc123');
  });

  it('returns the correct accessToken', () => {
    const store = useAccessStore();
    store.setAccessToken('xyz789');
    expect(store.accessToken).toBe('xyz789');
  });

  // 测试设置空的访问菜单列表
  it('handles empty accessMenus correctly', () => {
    const store = useAccessStore();
    store.setAccessMenus([]);
    expect(store.accessMenus).toEqual([]);
  });

  // 测试设置空的访问路由列表
  it('handles empty accessRoutes correctly', () => {
    const store = useAccessStore();
    store.setAccessRoutes([]);
    expect(store.accessRoutes).toEqual([]);
  });

  it('defaults persistLogin to false', () => {
    const store = useAccessStore();

    expect(store.persistLogin).toBe(false);
  });

  it('stores persisted access state in sessionStorage when persistLogin is false', () => {
    const key = 'access-store';
    const value = JSON.stringify({
      accessToken: 'session-token',
      persistLogin: false,
      refreshToken: 'refresh-token',
    });

    hybridAccessStorage.setItem(key, value);

    expect(sessionStorage.getItem(key)).toBe(value);
    expect(localStorage.getItem(key)).toBeNull();
    expect(hybridAccessStorage.getItem(key)).toBe(value);
  });

  it('stores persisted access state in localStorage when persistLogin is true', () => {
    const key = 'access-store';
    const value = JSON.stringify({
      accessToken: 'local-token',
      persistLogin: true,
      refreshToken: 'refresh-token',
    });

    hybridAccessStorage.setItem(key, value);

    expect(localStorage.getItem(key)).toBe(value);
    expect(sessionStorage.getItem(key)).toBeNull();
    expect(hybridAccessStorage.getItem(key)).toBe(value);
  });

  it('removes empty persisted access state from both storages', () => {
    const key = 'access-store';
    const staleValue = JSON.stringify({
      accessToken: 'stale-token',
      persistLogin: true,
      refreshToken: 'stale-refresh-token',
    });

    localStorage.setItem(key, staleValue);
    sessionStorage.setItem(key, staleValue);

    hybridAccessStorage.setItem(
      key,
      JSON.stringify({
        accessCodes: [],
        accessToken: null,
        persistLogin: false,
        refreshToken: null,
      }),
    );

    expect(localStorage.getItem(key)).toBeNull();
    expect(sessionStorage.getItem(key)).toBeNull();
  });
});
