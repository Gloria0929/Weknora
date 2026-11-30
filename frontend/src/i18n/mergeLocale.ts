/** Layer local product translations without replacing new upstream keys. */
export function mergeLocale<T extends Record<string, unknown>, U extends Record<string, unknown>>(base: T, overrides: U): T & U {
  const merged: Record<string, unknown> = { ...base }
  for (const [key, value] of Object.entries(overrides)) {
    const previous = merged[key]
    merged[key] = isRecord(previous) && isRecord(value) ? mergeLocale(previous, value) : value
  }
  return merged as T & U
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return !!value && typeof value === 'object' && !Array.isArray(value)
}
