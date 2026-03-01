import { useUserStore } from '@vben/stores';

import { defineStore } from 'pinia';

import { createRoleServiceClient } from '#/generated/api/admin/service/v1';
import { makeOrderBy, makeQueryString, makeUpdateMask } from '#/utils/query';
import { type Paging, requestClientRequestHandler } from '#/utils/request';

export const useRoleStore = defineStore('role', () => {
  const service = createRoleServiceClient(requestClientRequestHandler);
  const userStore = useUserStore();

  function mapRole(item: any): any {
    if (!item) return item;
    return {
      ...item,
      createdAt: item?.createdAt ?? item?.created_at,
      createdBy: item?.createdBy ?? item?.created_by,
      deletedAt: item?.deletedAt ?? item?.deleted_at,
      deletedBy: item?.deletedBy ?? item?.deleted_by,
      isProtected: item?.isProtected ?? item?.is_protected,
      sortOrder:
        item?.sortOrder ?? item?.sort_order ?? item?.sortId ?? item?.sort_id,
      tenantId: item?.tenantId ?? item?.tenant_id,
      tenantName: item?.tenantName ?? item?.tenant_name,
      updatedAt: item?.updatedAt ?? item?.updated_at,
      updatedBy: item?.updatedBy ?? item?.updated_by,
      permissions: item?.permissions ?? [],
    };
  }

  /**
   * 查询角色列表
   */
  async function listRole(
    paging?: Paging,
    formValues?: null | object,
    fieldMask?: null | string,
    orderBy?: null | string[],
  ) {
    const noPaging =
      paging?.page === undefined && paging?.pageSize === undefined;
    const ret = await service.List({
      // @ts-ignore proto generated code is error.
      fieldMask,
      orderBy: makeOrderBy(orderBy),
      query: makeQueryString(formValues, userStore.isTenantUser()),
      page: paging?.page,
      pageSize: paging?.pageSize,
      noPaging,
    });
    return {
      ...ret,
      items: ret.items?.map(mapRole),
    };
  }

  /**
   * 获取角色
   */
  async function getRole(id: number) {
    const item = await service.Get({ id });
    return mapRole(item);
  }

  /**
   * 创建角色
   */
  async function createRole(values: Record<string, any> = {}) {
    return await service.Create({
      // @ts-ignore proto generated code is error.
      data: {
        ...values,
      },
    });
  }

  /**
   * 更新角色
   */
  async function updateRole(id: number, values: Record<string, any> = {}) {
    if ('id' in values) delete values.id;

    return await service.Update({
      id,
      // @ts-ignore proto generated code is error.
      data: {
        ...values,
      },
      // @ts-ignore proto generated code is error.
      updateMask: makeUpdateMask(Object.keys(values ?? [])),
    });
  }

  /**
   * 删除角色
   */
  async function deleteRole(id: number) {
    return await service.Delete({ id });
  }

  function $reset() {}

  return {
    $reset,
    listRole,
    getRole,
    createRole,
    updateRole,
    deleteRole,
  };
});
