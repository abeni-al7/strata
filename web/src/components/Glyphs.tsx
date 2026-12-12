import type { Trend } from '../types'

/** Front symbols from a weather chart: a warm front's half-disc for files
 * being changed more lately, a cold front's triangle for files cooling off. */
export function TrendGlyph({ trend, withLabel = false }: { trend: Trend; withLabel?: boolean }) {
  if (trend === 'steady') {
    return withLabel ? <span className="trend trend-steady">Steady</span> : null
  }
  const warm = trend === 'warming'
  return (
    <span className={`trend trend-${trend}`} title={warm ? 'Warming: changed more in the second half of the window' : 'Cooling: changed less in the second half of the window'}>
      <svg width="22" height="10" viewBox="0 0 22 10" aria-hidden="true">
        <FrontShape warm={warm} />
      </svg>
      {withLabel ? (warm ? 'Warming' : 'Cooling') : <span className="sr-only">{warm ? 'warming' : 'cooling'}</span>}
    </span>
  )
}

/** A short front segment, 22 by 10 units: a line with two half-discs (warm)
 * or two triangles (cold) on it, as drawn on a synoptic chart. Two symbols
 * on a line read as a front rather than an up arrow. */
export function FrontShape({ warm }: { warm: boolean }) {
  return (
    <>
      <line x1="0" y1="9" x2="22" y2="9" stroke="currentColor" strokeWidth="1.5" />
      {warm ? (
        <path d="M2.5 9 A3.5 3.5 0 0 1 9.5 9 Z M12.5 9 A3.5 3.5 0 0 1 19.5 9 Z" fill="currentColor" />
      ) : (
        <path d="M2.5 9 L6 3 L9.5 9 Z M12.5 9 L16 3 L19.5 9 Z" fill="currentColor" />
      )}
    </>
  )
}

/** The Strata mark: concentric isobars around a warm centre. */
export function Mark({ size = 22 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 32 32" aria-hidden="true">
      <circle cx="16" cy="16" r="13" fill="none" stroke="var(--heat-2)" strokeWidth="1.8" />
      <circle cx="16" cy="16" r="8.5" fill="none" stroke="var(--heat-3)" strokeWidth="1.8" />
      <circle cx="16" cy="16" r="4" fill="var(--heat-4)" />
    </svg>
  )
}

export function PathLabel({ path, className = '' }: { path: string; className?: string }) {
  const i = path.lastIndexOf('/')
  return (
    <span className={`path ${className}`} title={path}>
      {i >= 0 && <span className="path-dir">{path.slice(0, i + 1)}</span>}
      <span className="path-base">{i >= 0 ? path.slice(i + 1) : path}</span>
    </span>
  )
}
