import { describe, expect, it } from 'vitest';

import {
  toUtcDateTimeLocalValue,
  toUtcIsoDateTimeOrNull,
  utcDateTimeDisplayValue,
} from './utc-date-time';

describe('UTC date-time helpers', () => {
  it('maps API timestamps to timezone-less UTC input values', () => {
    expect(toUtcDateTimeLocalValue('2025-06-01T12:30:45Z')).toBe('2025-06-01T12:30:45');
    expect(toUtcDateTimeLocalValue('2025-12-31T23:30:00+02:00')).toBe('2025-12-31T21:30:00');
  });

  it('interprets timezone-less input values as UTC', () => {
    expect(toUtcIsoDateTimeOrNull('2025-06-01T12:30:45')).toBe('2025-06-01T12:30:45.000Z');
  });

  it('renders readonly values as complete UTC timestamps', () => {
    expect(utcDateTimeDisplayValue('2025-06-01T12:30:45')).toBe('2025-06-01T12:30:45.000Z');
  });

  it('preserves invalid values and maps blank values to null', () => {
    expect(toUtcDateTimeLocalValue('invalid-date')).toBe('invalid-date');
    expect(toUtcIsoDateTimeOrNull('invalid-date')).toBe('invalid-date');
    expect(toUtcIsoDateTimeOrNull('')).toBeNull();
  });
});
