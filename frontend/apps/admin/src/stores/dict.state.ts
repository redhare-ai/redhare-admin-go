import { useUserStore } from '@vben/stores';

import { defineStore } from 'pinia';

import {
  createDictEntryServiceClient,
  createDictTypeServiceClient,
} from '#/generated/api/admin/service/v1';
import {
  normalizeListResponse,
  normalizeSnakeToCamel,
} from '#/utils/normalize';
import { makeOrderBy, makeQueryString, makeUpdateMask } from '#/utils/query';
import { type Paging, requestClientRequestHandler } from '#/utils/request';

export const useDictStore = defineStore('dict', () => {
  const dictTypeService = createDictTypeServiceClient(
    requestClientRequestHandler,
  );
  const dictEntryService = createDictEntryServiceClient(
    requestClientRequestHandler,
  );
  const userStore = useUserStore();

  /**
   * 查询字典类型列表
   */
  async function listDictType(
    paging?: Paging,
    formValues?: null | object,
    fieldMask?: null | string,
    orderBy?: null | string[],
  ) {
    const noPaging =
      paging?.page === undefined && paging?.pageSize === undefined;
    const ret = await dictTypeService.List({
      // @ts-ignore proto generated code is error.
      fieldMask,
      orderBy: makeOrderBy(orderBy),
      query: makeQueryString(formValues, userStore.isTenantUser()),
      page: paging?.page,
      pageSize: paging?.pageSize,
      noPaging,
    });
    return normalizeListResponse(ret);
  }

  /**
   * 查询字典项列表
   */
  async function listDictEntry(
    paging?: Paging,
    formValues?: null | object,
    fieldMask?: null | string,
    orderBy?: null | string[],
  ) {
    const noPaging =
      paging?.page === undefined && paging?.pageSize === undefined;
    const ret = await dictEntryService.List({
      // @ts-ignore proto generated code is error.
      fieldMask,
      orderBy: makeOrderBy(orderBy),
      query: makeQueryString(formValues, userStore.isTenantUser()),
      page: paging?.page,
      pageSize: paging?.pageSize,
      noPaging,
    });
    return normalizeListResponse(ret);
  }

  /**
   * 获取字典类型
   */
  async function getDictType(id: number) {
    const item = await dictTypeService.Get({ id });
    return normalizeSnakeToCamel(item);
  }

  /**
   * 获取字典类型
   */
  async function getDictTypeByCode(code: string) {
    const item = await dictTypeService.Get({ code });
    return normalizeSnakeToCamel(item);
  }

  /**
   * 创建字典类型
   */
  async function createDictType(values: Record<string, any> = {}) {
    const copyData = { ...values };
    delete copyData.id;
    return await dictTypeService.Create({
      // @ts-ignore proto generated code is error.
      data: copyData,
    });
  }

  /**
   * 创建字典项
   */
  async function createDictEntry(values: Record<string, any> = {}) {
    const copyData = { ...values };
    delete copyData.id;
    return await dictEntryService.Create({
      // @ts-ignore proto generated code is error.
      data: copyData,
    });
  }

  /**
   * 更新字典类型
   */
  async function updateDictType(id: number, values: Record<string, any> = {}) {
    return await dictTypeService.Update({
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
   * 更新字典项
   */
  async function updateDictEntry(id: number, values: Record<string, any> = {}) {
    return await dictEntryService.Update({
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
   * 删除字典类型
   */
  async function deleteDictType(ids: number[]) {
    return await dictTypeService.Delete({ ids });
  }

  /**
   * 删除字典项
   */
  async function deleteDictEntry(ids: number[]) {
    return await dictEntryService.Delete({ ids });
  }

  function $reset() {}

  return {
    $reset,
    listDictType,
    listDictEntry,
    getDictType,
    getDictTypeByCode,
    createDictType,
    createDictEntry,
    updateDictType,
    updateDictEntry,
    deleteDictType,
    deleteDictEntry,
  };
});
