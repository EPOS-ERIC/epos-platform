export type FormValidationIssue = {
  message: string;
  label: string;
  target: string;
};

export function isAbsoluteHttpsUrl(value: string): boolean {
  try {
    const url = new URL(value.trim());
    return url.protocol === 'https:' && Boolean(url.hostname);
  } catch {
    return false;
  }
}

export function urlComparisonKey(value: string): string {
  const normalized = value.trim();
  try {
    return new URL(normalized).href;
  } catch {
    return normalized;
  }
}

export function httpUrlValidationIssue(
  value: string | null | undefined,
  label: string,
  target: string,
  required = false
): FormValidationIssue | null {
  const normalized = value?.trim() ?? '';
  if (!normalized) {
    return required ? { message: `${label} is required.`, label, target } : null;
  }

  return isAbsoluteHttpsUrl(normalized)
    ? null
    : { message: `${label} must be an absolute HTTPS URL with a host.`, label, target };
}

export function httpUrlValidationMessage(
  value: string | null | undefined,
  label: string,
  required = false
): string | null {
  return httpUrlValidationIssue(value, label, '', required)?.message ?? null;
}
