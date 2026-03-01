function normalizeAuditText(value: null | string | undefined): string {
  const text = `${value ?? ''}`.trim();
  if (!text) {
    return '';
  }

  const normalized = text.toUpperCase();
  if (
    normalized === 'UNKNOWN' ||
    normalized === 'OTHER' ||
    normalized === 'UNSPECIFIED' ||
    normalized === 'N/A' ||
    normalized === 'NULL'
  ) {
    return '';
  }

  return text;
}

export function renderAuditGeoLocation(geoLocation?: {
  city?: null | string;
  province?: null | string;
}) {
  const province = normalizeAuditText(geoLocation?.province);
  const city = normalizeAuditText(geoLocation?.city);
  const parts = [province, city].filter(Boolean);
  return parts.length > 0 ? parts.join(' ') : '-';
}

export function renderAuditPlatform(deviceInfo?: {
  browserName?: null | string;
  osName?: null | string;
}) {
  const osName = normalizeAuditText(deviceInfo?.osName);
  const browserName = normalizeAuditText(deviceInfo?.browserName);
  const parts = [osName, browserName].filter(Boolean);
  return parts.length > 0 ? parts.join(' ') : '-';
}
