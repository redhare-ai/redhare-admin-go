import type { MenuRecordRaw } from '@vben-core/typings';
import type { RouteRecordRaw } from 'vue-router';

import { acceptHMRUpdate, defineStore } from 'pinia';

/**
 * @zh_CN 访问令牌类型
 */
type AccessToken = null | string;

/**
 * @zh_CN 访问权限相关状态定义
 */
interface AccessState {
  /**
   * 权限码
   */
  accessCodes: string[];
  /**
   * 可访问的菜单列表
   */
  accessMenus: MenuRecordRaw[];
  /**
   * 可访问的路由列表
   */
  accessRoutes: RouteRecordRaw[];
  /**
   * 登录 accessToken
   */
  accessToken: AccessToken;
  /**
   * accessToken 过期时间戳
   */
  accessTokenExpireTime?: number;
  /**
   * 是否已经检查过权限
   */
  isAccessChecked: boolean;
  /**
   * 登录是否过期
   */
  loginExpired: boolean;

  /**
   * 是否保持登录状态
   */
  persistLogin: boolean;

  /**
   * 登录 accessToken
   */
  refreshToken: AccessToken;

  /**
   * refreshToken 过期时间戳
   */
  refreshTokenExpireTime?: number;
}

function parsePersistedState(value: string) {
  try {
    return JSON.parse(value) as Partial<AccessState>;
  } catch {
    return null;
  }
}

function isEmptyPersistedState(state: null | Partial<AccessState>) {
  if (!state) {
    return false;
  }

  return (
    !state.accessToken &&
    !state.refreshToken &&
    (!state.accessCodes || state.accessCodes.length === 0) &&
    !state.accessTokenExpireTime &&
    !state.refreshTokenExpireTime
  );
}

export const hybridAccessStorage = {
  getItem(key: string) {
    return localStorage.getItem(key) ?? sessionStorage.getItem(key);
  },
  removeItem(key: string) {
    localStorage.removeItem(key);
    sessionStorage.removeItem(key);
  },
  setItem(key: string, value: string) {
    const state = parsePersistedState(value);
    if (isEmptyPersistedState(state)) {
      this.removeItem(key);
      return;
    }

    if (state?.persistLogin === false) {
      sessionStorage.setItem(key, value);
      localStorage.removeItem(key);
      return;
    }

    localStorage.setItem(key, value);
    sessionStorage.removeItem(key);
  },
};

/**
 * @zh_CN 访问权限相关状态管理
 */
export const useAccessStore = defineStore('core-access', {
  actions: {
    $reset() {
      this.accessToken = null;
      this.refreshToken = null;
      this.accessCodes = [];
      this.accessMenus = [];
      this.accessRoutes = [];
      this.isAccessChecked = false;
      this.loginExpired = false;
      this.accessTokenExpireTime = undefined;
      this.refreshTokenExpireTime = undefined;
      this.persistLogin = false;
    },
    /**
     * @zh_CN 检查 accessToken 是否过期
     */
    checkAccessTokenExpired(): boolean {
      if (!this.accessTokenExpireTime) {
        return true;
      }
      const now = Date.now();
      return now >= this.accessTokenExpireTime;
    },
    /**
     * @zh_CN 检查 refreshToken 是否过期
     */
    checkRefreshTokenExpired(): boolean {
      if (!this.refreshTokenExpireTime) {
        return true;
      }
      const now = Date.now();
      return now >= this.refreshTokenExpireTime;
    },
    setAccessCodes(codes: string[]) {
      this.accessCodes = codes;
    },
    setAccessMenus(menus: MenuRecordRaw[]) {
      this.accessMenus = menus;
    },
    setAccessRoutes(routes: RouteRecordRaw[]) {
      this.accessRoutes = routes;
    },
    setAccessToken(token: AccessToken) {
      this.accessToken = token;
    },
    setAccessTokenExpireTime(accessTokenExpireTime: number) {
      this.accessTokenExpireTime = accessTokenExpireTime;
    },
    setIsAccessChecked(isAccessChecked: boolean) {
      this.isAccessChecked = isAccessChecked;
    },

    setLoginExpired(loginExpired: boolean) {
      this.loginExpired = loginExpired;
    },

    setPersistLogin(persistLogin: boolean) {
      this.persistLogin = persistLogin;
    },
    setRefreshToken(token: AccessToken) {
      this.refreshToken = token;
    },
    setRefreshTokenExpireTime(refreshTokenExpireTime: number) {
      this.refreshTokenExpireTime = refreshTokenExpireTime;
    },
  },
  persist: {
    // 持久化到 localStorage 或 sessionStorage，取决于保持登录开关
    pick: [
      'accessToken',
      'refreshToken',
      'accessCodes',
      'refreshTokenExpireTime',
      'accessTokenExpireTime',
      'persistLogin',
    ],
    storage: hybridAccessStorage,
  },
  state: (): AccessState => ({
    accessCodes: [],
    accessMenus: [],
    accessRoutes: [],
    accessToken: null,
    accessTokenExpireTime: undefined,
    isAccessChecked: false,
    loginExpired: false,
    persistLogin: false,
    refreshToken: null,
    refreshTokenExpireTime: undefined,
  }),
});

// 解决热更新问题
const hot = import.meta.hot;
if (hot) {
  hot.accept(acceptHMRUpdate(useAccessStore, hot));
}
