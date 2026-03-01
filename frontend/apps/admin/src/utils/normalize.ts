/**
 * Recursively converts all snake_case keys in an object to camelCase.
 * This is needed because the backend uses `UseProtoNames: true` in protojson,
 * which emits snake_case field names, while the frontend expects camelCase.
 *
 * @param obj - The object (or array) to normalize.
 * @returns A new object with camelCase keys.
 */
export function normalizeSnakeToCamel<T = any>(obj: T): T {
  if (obj === null || obj === undefined) return obj;

  if (Array.isArray(obj)) {
    return obj.map((item) => normalizeSnakeToCamel(item)) as T;
  }

  if (typeof obj === 'object' && !(obj instanceof Date)) {
    const result: Record<string, any> = {};
    for (const [key, value] of Object.entries(obj as Record<string, any>)) {
      const camelKey = key.replace(/_([a-z])/g, (_, letter) =>
        letter.toUpperCase(),
      );
      // If camelCase key already exists with a value, prefer it over the snake_case version
      if (camelKey !== key && camelKey in (obj as Record<string, any>)) {
        const existing = (obj as Record<string, any>)[camelKey];
        result[camelKey] =
          existing !== undefined && existing !== null
            ? normalizeSnakeToCamel(existing)
            : normalizeSnakeToCamel(value);
      } else {
        result[camelKey] = normalizeSnakeToCamel(value);
      }
    }
    return result as T;
  }

  return obj;
}

/**
 * Normalizes a paged list response from the backend.
 * Maps all items in the `items` array from snake_case to camelCase.
 */
export function normalizeListResponse<T extends { items?: any[]; total?: any }>(
  response: T,
): T {
  return {
    ...response,
    items: response.items
      ? response.items.map((item: any) => normalizeSnakeToCamel(item))
      : [],
  };
}
