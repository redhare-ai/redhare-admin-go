import { useUserStore } from '@vben/stores';

import { defineStore } from 'pinia';

import {
  type auditservicev1_ApiAuditLog as ApiAuditLog,
  createApiAuditLogServiceClient,
} from '#/generated/api/admin/service/v1';
import { makeOrderBy, makeQueryString } from '#/utils/query';
import { type Paging, requestClientRequestHandler } from '#/utils/request';

export const useApiAuditLogStore = defineStore('api-audit-log', () => {
  const service = createApiAuditLogServiceClient(requestClientRequestHandler);
  const userStore = useUserStore();

  function normalizeApiAuditLogItem(item: any): ApiAuditLog {
    const deviceInfo = item?.deviceInfo ?? item?.device_info ?? {};
    const geoLocation = item?.geoLocation ?? item?.geo_location ?? {};

    return {
      ...item,
      createdAt: item?.createdAt ?? item?.created_at,
      httpMethod: item?.httpMethod ?? item?.http_method,
      ipAddress: item?.ipAddress ?? item?.ip_address,
      latencyMs: item?.latencyMs ?? item?.latency_ms,
      requestId: item?.requestId ?? item?.request_id,
      requestUri: item?.requestUri ?? item?.request_uri,
      statusCode: item?.statusCode ?? item?.status_code,
      deviceInfo: {
        ...deviceInfo,
        osName: deviceInfo?.osName ?? deviceInfo?.os_name,
        osVersion: deviceInfo?.osVersion ?? deviceInfo?.os_version,
        browserName: deviceInfo?.browserName ?? deviceInfo?.browser_name,
        browserVersion:
          deviceInfo?.browserVersion ?? deviceInfo?.browser_version,
        userAgent: deviceInfo?.userAgent ?? deviceInfo?.user_agent,
        clientId: deviceInfo?.clientId ?? deviceInfo?.client_id,
        clientName: deviceInfo?.clientName ?? deviceInfo?.client_name,
      },
      geoLocation: {
        ...geoLocation,
        countryCode: geoLocation?.countryCode ?? geoLocation?.country_code,
        addressRemark:
          geoLocation?.addressRemark ?? geoLocation?.address_remark,
      },
    };
  }

  /**
   * 查询API日志列表
   */
  async function listApiAuditLog(
    paging?: Paging,
    formValues?: null | object,
    fieldMask?: null | string,
    orderBy?: null | string[],
  ) {
    const noPaging =
      paging?.page === undefined && paging?.pageSize === undefined;
    const response = await service.List({
      // @ts-ignore proto generated code is error.
      fieldMask,
      orderBy: makeOrderBy(orderBy),
      query: makeQueryString(formValues, userStore.isTenantUser()),
      page: paging?.page,
      pageSize: paging?.pageSize,
      noPaging,
    });
    const items = Array.isArray(response?.items)
      ? response.items.map((item: any) => normalizeApiAuditLogItem(item))
      : [];

    return {
      ...response,
      items,
      total: Number(response?.total ?? 0),
    };
  }

  /**
   * 查询API日志
   */
  async function getApiAuditLog(id: number) {
    const item = await service.Get({ id });
    return normalizeApiAuditLogItem(item);
  }

  function $reset() {}

  return {
    $reset,
    listApiAuditLog,
    getApiAuditLog,
  };
});
