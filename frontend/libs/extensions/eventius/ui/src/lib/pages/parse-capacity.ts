/**
 * Ionic's `<ion-input type="number">` delivers a number (or null when the
 * field is cleared) through ngModel even when the component property is
 * declared as a string — so capacity parsing must accept both shapes.
 * Regression: calling .trim() on the number crashed create-event submit.
 */
export type CapacityInput = string | number | null | undefined;

/** Returns the capacity as a positive integer, or undefined when the input
 * is empty or not a valid positive whole number. */
export function parseCapacity(value: CapacityInput): number | undefined {
  if (value === null || value === undefined) {
    return undefined;
  }
  if (typeof value === 'number') {
    return Number.isInteger(value) && value > 0 ? value : undefined;
  }
  const trimmed = value.trim();
  if (!trimmed) {
    return undefined;
  }
  const parsed = parseInt(trimmed, 10);
  return parsed > 0 ? parsed : undefined;
}

/** True when the user explicitly cleared the field (edit sends null to
 * remove the cap in that case; invalid non-empty input touches nothing). */
export function isCapacityCleared(value: CapacityInput): boolean {
  return (
    value === null ||
    value === undefined ||
    (typeof value === 'string' && !value.trim())
  );
}
