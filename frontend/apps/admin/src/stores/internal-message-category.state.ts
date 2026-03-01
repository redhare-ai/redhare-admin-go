import { useUserStore } from '@vben/stores';

import { defineStore } from 'pinia';

import { createInternalMessageCategoryServiceClient } from '#/generated/api/admin/service/v1';
import { makeOrderBy, makeQueryString, makeUpdateMask } from '#/utils/query';
import { type Paging, requestClientRequestHandler } from '#/utils/request';

export const useInternalMessageCategoryStore = defineStore(
  'internal_message_category',
  () => {
    const service = createInternalMessageCategoryServiceClient(
      requestClientRequestHandler,
    );

    const userStore = useUserStore();

    function mapCategory(item: any): any {
      if (!item) return item;
      return {
        ...item,
        createdAt: item?.createdAt ?? item?.created_at,
        createdBy: item?.createdBy ?? item?.created_by,
        deletedAt: item?.deletedAt ?? item?.deleted_at,
        deletedBy: item?.deletedBy ?? item?.deleted_by,
        iconUrl: item?.iconUrl ?? item?.icon_url,
        isEnabled: item?.isEnabled ?? item?.is_enabled,
        sortOrder:
          item?.sortOrder ?? item?.sort_order ?? item?.sortId ?? item?.sort_id,
        tenantId: item?.tenantId ?? item?.tenant_id,
        tenantName: item?.tenantName ?? item?.tenant_name,
        updatedAt: item?.updatedAt ?? item?.updated_at,
        updatedBy: item?.updatedBy ?? item?.updated_by,
      };
    }

    /**
     * 查询通知消息列表
     */
    async function listInternalMessageCategory(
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
        items: ret.items?.map(mapCategory),
      };
    }

    /**
     * 获取通知消息
     */
    async function getInternalMessageCategory(id: number) {
      const item = await service.Get({ id });
      return mapCategory(item);
    }

    /**
     * 创建通知消息
     */
    async function createInternalMessageCategory(
      values: Record<string, any> = {},
    ) {
      return await service.Create({
        // @ts-ignore proto generated code is error.
        data: {
          ...values,
        },
      });
    }

    /**
     * 更新通知消息
     */
    async function updateInternalMessageCategory(
      id: number,
      values: Record<string, any> = {},
    ) {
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
     * 删除通知消息
     */
    async function deleteInternalMessageCategory(id: number) {
      return await service.Delete({
        id,
      });
    }

    function $reset() {}

    return {
      $reset,
      listInternalMessageCategory,
      getInternalMessageCategory,
      createInternalMessageCategory,
      updateInternalMessageCategory,
      deleteInternalMessageCategory,
    };
  },
);
