import type { OwnerStatus } from '../types'

/**
 * Heat levels 0..5 follow a log scale of revisions within the window, so one
 * file changed 900 times does not flatten every other file to level 1.
 * Level 0 means "not changed in this window".
 */
export const HEAT_LEVELS = 5

export function heatLevel(revisions: number, maxRevisions: number): number {
  if (revisions <= 0 || maxRevisions <= 0) return 0
  const t = Math.log1p(revisions) / Math.log1p(maxRevisions)
  return Math.max(1, Math.min(HEAT_LEVELS, Math.ceil(t * HEAT_LEVELS)))
}

/** Smallest revision count that reaches each level, for the legend. */
export function levelThresholds(maxRevisions: number): number[] {
  const out: number[] = []
  for (let level = 1; level <= HEAT_LEVELS; level++) {
    let lo = 1
    while (lo <= maxRevisions && heatLevel(lo, maxRevisions) < level) lo++
    out.push(Math.min(lo, Math.max(maxRevisions, 1)))
  }
  return out
}

export const heatVar = (level: number) => `var(--heat-${level})`

export const statusVar: Record<OwnerStatus, string> = {
  active: 'var(--own-active)',
  quiet: 'var(--own-quiet)',
  gone: 'var(--own-gone)',
}

export const statusLabel: Record<OwnerStatus, string> = {
  active: 'Owner active',
  quiet: 'Owner quiet 3–12 months',
  gone: 'Owner gone over a year',
}
