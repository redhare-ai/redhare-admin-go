import { useUserStore } from '@vben/stores';

import { defineStore } from 'pinia';

import { createPolicyEvaluationLogServiceClient } from '#/generated/api/admin/service/v1';
import {
  normalizeListResponse,
  normalizeSnakeToCamel,
} from '#/utils/normalize';
import { makeOrderBy, makeQueryString } from '#/utils/query';
import { type Paging, requestClientRequestHandler } from '#/utils/request';

export const usePolicyEvaluationLogStore = defineStore(
  'policy-evaluation-log',
  () => {
    const service = createPolicyEvaluationLogServiceClient(
      requestClientRequestHandler,
    );

    const userStore = useUserStore();

    /**
     * 查询权限变更审计日志列表
     */
    async function listPolicyEvaluationLog(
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
      return normalizeListResponse(ret);
    }

    /**
     * 查询权限变更审计日志日志
     */
    async function getPolicyEvaluationLog(id: number) {
      const item = await service.Get({ id });
      return normalizeSnakeToCamel(item);
    }

    function $reset() {}

    return {
      $reset,
      listPolicyEvaluationLog,
      getPolicyEvaluationLog,
    };
  },
);
