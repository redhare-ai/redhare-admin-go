import { useAccessStore, useUserStore } from '@vben/stores';

import { $t } from '#/locales';

const platformAdminCodes = new Set([
  'platform:admin',
  'sys:platform_admin',
  'super_admin',
]);

function collectAuthorizationCodes(): string[] {
  const userStore = useUserStore();
  const accessStore = useAccessStore();

  return [
    ...(userStore.userInfo?.roles ?? []),
    ...(userStore.userRoles ?? []),
    ...(accessStore.accessCodes ?? []),
  ];
}

export function isPlatformAdmin(): boolean {
  return collectAuthorizationCodes().some((code) =>
    platformAdminCodes.has(code),
  );
}

export function assertPlatformAdmin(action?: string): void {
  if (isPlatformAdmin()) {
    return;
  }
  if (action) {
    throw new Error(
      `${action}: ${$t('page.tenant.database.permissionDenied')}`,
    );
  }
  throw new Error($t('page.tenant.database.permissionDenied'));
}

export function isTenantDatabaseAdminPath(path: string): boolean {
  const normalized = path.trim().replace(/^\/+/, '');
  if (normalized === 'admin/v1/tenants/databases') {
    return true;
  }
  if (normalized === 'admin/v1/tenants/databases:reload') {
    return true;
  }
  return /^admin\/v1\/tenants\/\d+\/database$/.test(normalized);
}
