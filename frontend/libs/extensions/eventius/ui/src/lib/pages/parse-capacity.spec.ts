import { describe, expect, it } from 'vitest';
import { isCapacityCleared, parseCapacity } from './parse-capacity';

describe('parseCapacity', () => {
  it('accepts a number from ion-input type="number" (regression: .trim crash)', () => {
    expect(parseCapacity(30)).toBe(30);
    expect(parseCapacity(1)).toBe(1);
  });

  it('rejects non-positive and non-integer numbers', () => {
    expect(parseCapacity(0)).toBeUndefined();
    expect(parseCapacity(-5)).toBeUndefined();
    expect(parseCapacity(2.5)).toBeUndefined();
    expect(parseCapacity(NaN)).toBeUndefined();
  });

  it('parses positive-integer strings, tolerating whitespace', () => {
    expect(parseCapacity('30')).toBe(30);
    expect(parseCapacity(' 12 ')).toBe(12);
  });

  it('returns undefined for empty, cleared, or invalid strings', () => {
    expect(parseCapacity('')).toBeUndefined();
    expect(parseCapacity('   ')).toBeUndefined();
    expect(parseCapacity('abc')).toBeUndefined();
    expect(parseCapacity('0')).toBeUndefined();
    expect(parseCapacity('-3')).toBeUndefined();
    expect(parseCapacity(null)).toBeUndefined();
    expect(parseCapacity(undefined)).toBeUndefined();
  });
});

describe('isCapacityCleared', () => {
  it('is true for null/undefined/blank string', () => {
    expect(isCapacityCleared(null)).toBe(true);
    expect(isCapacityCleared(undefined)).toBe(true);
    expect(isCapacityCleared('')).toBe(true);
    expect(isCapacityCleared('  ')).toBe(true);
  });

  it('is false for any number or non-blank string (even invalid ones)', () => {
    expect(isCapacityCleared(0)).toBe(false);
    expect(isCapacityCleared(30)).toBe(false);
    expect(isCapacityCleared('abc')).toBe(false);
    expect(isCapacityCleared('30')).toBe(false);
  });
});
