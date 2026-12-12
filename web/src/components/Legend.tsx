import type { Lens } from '../types'
import { HEAT_LEVELS, heatVar, levelThresholds } from '../lib/heat'
import { num } from '../lib/format'
import { TrendGlyph } from './Glyphs'

/** Map key. Heat steps carry their revision thresholds and ring counts, so
 * colour is never the only way to read intensity. */
export function Legend({ lens, maxRevisions, compact = false }: { lens: Lens; maxRevisions: number; compact?: boolean }) {
  if (lens === 'knowledge') return null
  if (lens === 'coupling') {
    return (
      <div className="legend" aria-label="Map key">
        <span className="legend-item">
          <span className="swatch" style={{ background: 'var(--tint-1)' }} aria-hidden="true" />
          Coupled to another file
        </span>
        <span className="legend-item">
          <span className="swatch" style={{ background: 'var(--tint-3)' }} aria-hidden="true" />
          Partner of the selected file
        </span>
        <span className="legend-item">
          <svg width="28" height="10" aria-hidden="true">
            <path d="M1 9 Q14 -3 27 9" fill="none" stroke="var(--rail)" strokeWidth="2" />
          </svg>
          Thicker line, stronger coupling
        </span>
        <span className="legend-note">Circle size is lines of code</span>
      </div>
    )
  }
  const t = levelThresholds(maxRevisions)
  return (
    <div className="legend" aria-label="Map key">
      {!compact && <span className="legend-title">Changes in window</span>}
      <ol className="heat-key">
        {Array.from({ length: HEAT_LEVELS }, (_, i) => (
          <li key={i}>
            <svg width="22" height="22" viewBox="0 0 22 22" aria-hidden="true">
              <circle cx="11" cy="11" r="10" fill={heatVar(i + 1)} stroke="var(--hairline-strong)" />
              {Array.from({ length: i }, (_, r) => (
                <circle key={r} cx="11" cy="11" r={10 * (1 - (r + 1) * 0.19)} fill="none" stroke="var(--isobar)" strokeWidth="0.9" />
              ))}
            </svg>
            <span>{i === HEAT_LEVELS - 1 ? `${num(t[i]!)}+` : num(t[i]!)}</span>
          </li>
        ))}
      </ol>
      <span className="legend-fronts">
        <TrendGlyph trend="warming" withLabel />
        <TrendGlyph trend="cooling" withLabel />
      </span>
      {!compact && <span className="legend-note">Circle size is lines of code. Rings mark heat, like isobars.</span>}
    </div>
  )
}
