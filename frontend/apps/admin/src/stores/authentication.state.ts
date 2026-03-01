import type { Recordable, UserInfo } from '@vben/types';

import { ref } from 'vue';
import { useRouter } from 'vue-router';

import { DEFAULT_HOME_PATH, LOGIN_PATH } from '@vben/constants';
import { preferences } from '@vben/preferences';
import { resetAllStores, useAccessStore, useUserStore } from '@vben/stores';

import { notification } from 'ant-design-vue';
import CryptoJS from 'crypto-js';
import { defineStore } from 'pinia';

import {
  createAdminPortalServiceClient,
  createAuthenticationServiceClient,
  createUserProfileServiceClient,
} from '#/generated/api/admin/service/v1';
import { $t } from '#/locales';
import { requestClient, requestClientRequestHandler } from '#/utils/request';

type RefreshTokenFunc = () => Promise<string> | string;

const ACCESS_TOKEN_REFRESH_INTERVAL = 90 * 60 * 1000; // 1.5 小时
const REFRESH_TOKEN_REFRESH_INTERVAL = 12 * 60 * 60 * 1000; // 12 小时
const ACCESS_TOKEN_REFRESH_AHEAD = 2 * 60 * 1000; // 提前 2 分钟刷新
const MIN_REFRESH_INTERVAL = 30 * 1000; // 最小刷新间隔 30 秒

let refreshTimer: null | ReturnType<typeof setTimeout> = null;
let refreshCallback: null | RefreshTokenFunc = null;

let isReauthenticating = false;

/**
 * 认证状态管理
 */
export const useAuthStore = defineStore('auth', () => {
  const accessStore = useAccessStore();
  const userStore = useUserStore();
  const router = useRouter();

  const loginLoading = ref(false);

  const authnService = createAuthenticationServiceClient(
    requestClientRequestHandler,
  );
  const adminPortalService = createAdminPortalServiceClient(
    requestClientRequestHandler,
  );
  const userProfileService = createUserProfileServiceClient(
    requestClientRequestHandler,
  );

  /**
   * 加密数据
   * @param data 待加密数据
   * @param key 密钥
   * @param iv 初始向量
   */
  function encryptData(data: string, key: string, iv: string): string {
    const keyHex = CryptoJS.enc.Utf8.parse(key);
    const ivHex = CryptoJS.enc.Utf8.parse(iv);
    const encrypted = CryptoJS.AES.encrypt(data, keyHex, {
      iv: ivHex,
      mode: CryptoJS.mode.CBC,
      padding: CryptoJS.pad.Pkcs7,
    });
    return encrypted.toString();
  }

  /**
   * 加密密码
   * @param password 明文密码
   */
  function encryptPassword(password: string): string {
    const key = import.meta.env.VITE_AES_KEY;
    if (!key) {
      throw new Error('VITE_AES_KEY is not set in environment');
    }
    return encryptData(password, key, key);
  }

  /**
   * 异步处理登录操作
   * Asynchronously handle the login process
   * @param params 登录表单数据
   * @param onSuccess
   */
  async function authLogin(
    params: Recordable<any>,
    onSuccess?: () => Promise<void> | void,
  ): Promise<{ userInfo: null | UserInfo } | null> {
    // 异步处理用户登录操作并获取 accessToken
    let userInfo: null | UserInfo = null;
    try {
      loginLoading.value = true;
      accessStore.setPersistLogin(params.keepLogin !== false);

      const resp = await authnService.Login({
        username: params.username,
        password: encryptPassword(params.password),
        grant_type: 'password',
      });

      const accessToken = (resp as any).access_token;
      const refresh_token = (resp as any).refresh_token;
      let expiresIn = (resp as any).expires_in;
      let refreshExpiresIn = (resp as any).refresh_expires_in;

      const expiresInSec = Number(expiresIn);
      expiresIn =
        !Number.isFinite(expiresInSec) || expiresInSec <= 0
          ? Date.now() + ACCESS_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(expiresInSec * 1000);

      const refreshExpiresInSec = Number(refreshExpiresIn);
      refreshExpiresIn =
        !Number.isFinite(refreshExpiresInSec) || refreshExpiresInSec <= 0
          ? Date.now() + REFRESH_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(refreshExpiresInSec * 1000);

      // 如果成功获取到 accessToken
      if (accessToken) {
        accessStore.setAccessToken(accessToken);
        accessStore.setAccessTokenExpireTime(expiresIn);

        if (refresh_token) {
          accessStore.setRefreshToken(refresh_token);
          accessStore.setRefreshTokenExpireTime(refreshExpiresIn);
          startRefreshTimer();
        }

        // 先拉取用户信息，再初始化租户上下文，然后获取权限码。
        // 避免在租户上下文未就绪时提前请求权限，导致上下文错乱。
        const fetchUserInfoResult = await fetchUserInfo();

        userInfo = fetchUserInfoResult;
        if (!userInfo) {
          throw new Error($t('authentication.loginFailedDesc'));
        }

        userStore.setUserInfo(userInfo);
        await initializeTenantContext();

        const fetchAccessCodeResult = await fetchAccessCodes();
        accessStore.setAccessCodes(fetchAccessCodeResult.codes ?? []);

        if (accessStore.loginExpired) {
          accessStore.setLoginExpired(false);
        } else {
          onSuccess
            ? await onSuccess?.()
            : await router.push(userInfo.homePath || DEFAULT_HOME_PATH);
        }

        if (userInfo?.realname) {
          notification.success({
            description: `${$t('authentication.loginSuccessDesc')}:${userInfo?.realname}`,
            duration: 3,
            message: $t('authentication.loginSuccess'),
          });
        }
      }
    } catch (error) {
      await _doLogout();

      // 处理登录错误
      if (error instanceof Error) {
        notification.error({
          message: $t('authentication.loginFailed'),
          description: error.message,
        });
      } else {
        notification.error({
          message: $t('authentication.loginFailed'),
          description: $t('authentication.loginFailedDesc'),
        });
      }
      return null;
    } finally {
      loginLoading.value = false;
    }

    return {
      userInfo,
    };
  }

  /**
   * 用户登出
   * @param redirect 是否重定向到登录页
   */
  async function logout(redirect: boolean = true) {
    try {
      if (accessStore.accessToken !== null && accessStore.accessToken !== '') {
        await authnService.Logout({});
      }
    } catch {
      // 忽略错误
    }

    await _doLogout(redirect);
  }

  /**
   * 执行登出操作
   * @param redirect 是否重定向到登录页
   */
  async function _doLogout(redirect: boolean = true) {
    console.log('_doLogout');

    // 停止定时刷新
    _stopRefreshTimer();

    resetAllStores();

    accessStore.setLoginExpired(false);

    loginLoading.value = false;

    console.log('currentRoute', router.currentRoute.value);
    // 如果当前页是登录页，则不处理
    if (router.currentRoute.value.path === LOGIN_PATH) return;

    // 回登录页带上当前路由地址
    await router.replace({
      path: LOGIN_PATH,
      query: redirect
        ? {
            redirect: encodeURIComponent(router.currentRoute.value.fullPath),
          }
        : {},
    });
  }

  /**
   * 刷新访问令牌
   */
  async function refreshToken(): Promise<string> {
    if (!accessStore.refreshToken) {
      await reauthenticate();
      return '';
    }

    try {
      const currentUserId =
        typeof userStore.userInfo?.id === 'number'
          ? userStore.userInfo.id
          : undefined;
      const resp = await authnService.RefreshToken({
        grant_type: 'refresh_token',
        refresh_token: accessStore.refreshToken ?? '',
        user_id: currentUserId,
      });

      const newAccessToken = (resp as any).access_token;
      const newRefreshToken = (resp as any).refresh_token;

      let expiresIn = (resp as any).expires_in;
      let refreshExpiresIn = (resp as any).refresh_expires_in;

      const expiresInSec = Number(expiresIn);
      expiresIn =
        !Number.isFinite(expiresInSec) || expiresInSec <= 0
          ? Date.now() + ACCESS_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(expiresInSec * 1000);

      const refreshExpiresInSec = Number(refreshExpiresIn);
      refreshExpiresIn =
        !Number.isFinite(refreshExpiresInSec) || refreshExpiresInSec <= 0
          ? Date.now() + REFRESH_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(refreshExpiresInSec * 1000);

      accessStore.setAccessTokenExpireTime(expiresIn);
      accessStore.setRefreshTokenExpireTime(refreshExpiresIn);

      accessStore.setAccessToken(newAccessToken ?? null);
      accessStore.setRefreshToken(newRefreshToken ?? null);

      return newAccessToken ?? '';
    } catch (error) {
      console.error('刷新 access token 失败', error);
      await reauthenticate();
      return '';
    }
  }

  /**
   * 重新认证
   */
  async function reauthenticate(): Promise<void> {
    if (isReauthenticating) {
      return;
    }
    isReauthenticating = true;

    try {
      console.warn('Access token or refresh token is invalid or expired.');

      // 停止定时刷新并清理回调，防止继续触发刷新请求
      _stopRefreshTimer();

      accessStore.setAccessToken(null);
      accessStore.setRefreshToken(null);
      accessStore.setIsAccessChecked(false);
      accessStore.setAccessCodes([]);

      if (
        preferences.app.loginExpiredMode === 'modal' &&
        accessStore.isAccessChecked
      ) {
        accessStore.setLoginExpired(true);
      } else {
        // 非 modal 模式直接登出并跳转登录页
        await logout();
      }
    } finally {
      isReauthenticating = false;
    }
  }

  /**
   * 拉取用户信息
   */
  async function fetchUserInfo() {
    try {
      return (await userProfileService.GetUser({})) as unknown as UserInfo;
    } catch (error) {
      console.error('fetchUserInfo failed:', error);
      await _doLogout();
      return null;
    }
  }

  /**
   * 初始化租户上下文：
   * - 拉取当前用户可访问租户
   * - 同步 active tenant（不强制刷新页面）
   */
  async function initializeTenantContext() {
    try {
      const resp = await requestClient.request('admin/v1/me/tenants', {
        method: 'GET',
      });
      const items = (resp as any)?.items;
      if (Array.isArray(items)) {
        userStore.setAvailableTenants(items);
        if (userStore.tenantId) {
          userStore.setActiveTenant(userStore.tenantId, { reload: false });
        }
      }
    } catch (error) {
      // 租户列表初始化失败不阻断登录流程，交由布局中的租户切换器继续重试
      console.warn('initializeTenantContext failed:', error);
      userStore.setAvailableTenants([]);
    }
  }

  /**
   * 获取用户权限码
   */
  async function fetchAccessCodes() {
    return await adminPortalService.GetMyPermissionCode({});
  }

  /**
   * 启动定时刷新
   * @param cb 刷新回调函数
   */
  function _startRefreshTimer(cb?: RefreshTokenFunc): void {
    // 先停止已存在的调度
    _stopRefreshTimer();

    if (cb) {
      refreshCallback = cb;
    }

    if (refreshCallback === null) {
      return;
    }

    const getNextRefreshDelay = () => {
      const now = Date.now();
      // 优先根据 access token 过期时间调度，避免无操作时 access token 先过期导致被踢出
      if (
        accessStore.accessTokenExpireTime &&
        accessStore.accessTokenExpireTime > now
      ) {
        const timeToExpire = accessStore.accessTokenExpireTime - now;
        const refreshAhead = Math.min(
          ACCESS_TOKEN_REFRESH_AHEAD,
          Math.floor(timeToExpire * 0.2),
        );
        return Math.max(MIN_REFRESH_INTERVAL, timeToExpire - refreshAhead);
      }

      // 兜底：如果 access token 过期时间缺失，保持原有固定间隔策略
      return ACCESS_TOKEN_REFRESH_INTERVAL;
    };

    // 使用 self-scheduling 的 setTimeout，避免并发刷新
    const schedule = async () => {
      try {
        // 在每次触发前校验是否仍有 refresh token
        if (!accessStore.refreshToken) {
          // 若无 refresh token，触发重认证并停止后续调度
          await reauthenticate();
          return;
        }
        await refreshCallback?.();
      } catch (error) {
        console.error('refreshToken 定时刷新失败', error);
        // 刷新失败通常会触发 reauthenticate()，无需额外处理
      } finally {
        // 只有在回调仍然存在时才继续调度
        if (refreshCallback) {
          refreshTimer = globalThis.setTimeout(schedule, getNextRefreshDelay());
        }
      }
    };

    // 首次在间隔后执行（不立即执行）
    refreshTimer = globalThis.setTimeout(schedule, getNextRefreshDelay());
  }

  /**
   * 停止定时器
   */
  function _stopRefreshTimer(): void {
    if (refreshTimer !== null) {
      globalThis.clearTimeout(refreshTimer);
      refreshTimer = null;
      // 清除回调，防止后续意外触发
      refreshCallback = null;
    }
  }

  function startRefreshTimer() {
    _startRefreshTimer(refreshToken);
  }

  function $reset() {
    loginLoading.value = false;
    _stopRefreshTimer();
  }

  return {
    $reset,
    authLogin,
    fetchUserInfo,
    fetchAccessCodes,
    loginLoading,
    logout,
    initializeTenantContext,
    refreshToken,
    reauthenticate,
    startRefreshTimer,
  };
});
