const EXPLICIT_TIMEZONE_PATTERN = /(?:Z|[+-]\d{2}:\d{2})$/i;

export function toUtcDateTimeLocalValue(value: string): string {
  const date = parseUtcDateTime(value);
  if (Number.isNaN(date.getTime())) return value;

  return date.toISOString().replace(/Z$/, '').replace(/\.000$/, '');
}

export function toUtcIsoDateTimeOrNull(value: string | null | undefined): string | null {
  if (!value?.trim()) return null;

  const date = parseUtcDateTime(value);
  return Number.isNaN(date.getTime()) ? value : date.toISOString();
}

export function utcDateTimeDisplayValue(value: string): string {
  return toUtcIsoDateTimeOrNull(value) ?? '';
}

function parseUtcDateTime(value: string): Date {
  const normalized = value.trim();
  return new Date(EXPLICIT_TIMEZONE_PATTERN.test(normalized) ? normalized : `${normalized}Z`);
}
