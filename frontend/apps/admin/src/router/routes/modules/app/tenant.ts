import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

const tenant: RouteRecordRaw[] = [
  {
    path: '/tenant',
    name: 'TenantManagement',
    component: BasicLayout,
    redirect: '/tenant/members',
    meta: {
      order: 2000,
      icon: 'lucide:building-2',
      title: $t('menu.tenant.moduleName'),
      authority: ['sys:platform_admin'],
    },
    children: [
      {
        path: 'members',
        name: 'TenantMemberManagement',
        meta: {
          order: 1,
          icon: 'lucide:users',
          title: $t('menu.tenant.member'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/tenant/tenant/index.vue'),
      },
      {
        path: 'databases',
        name: 'TenantDatabaseManagement',
        meta: {
          order: 2,
          icon: 'lucide:database',
          title: $t('menu.tenant.database'),
          authority: ['sys:platform_admin'],
          requiresPlatformAdmin: true,
        },
        component: () => import('#/views/app/tenant/database/index.vue'),
      },
      {
        path: 'required',
        name: 'TenantContextRequired',
        meta: {
          hideInMenu: true,
          hideInTab: true,
          title: $t('page.tenant.context.moduleName'),
          authority: ['sys:platform_admin'],
        },
        component: () => import('#/views/app/tenant/tenant-required.vue'),
      },
    ],
  },
];

export default tenant;
