import { useId } from 'react'
import type { Window } from '../types'
import { month, num } from '../lib/format'

/** Commit activity across the window, drawn as a barograph's stepped trace. */
export function Barograph({ win }: { win: Window }) {
  const id = useId()
  const w = 320
  const h = 44
  const data = win.activity
  const peak = Math.max(1, ...data)
  const peakAt = data.indexOf(peak)
  const step = w / Math.max(1, data.length)
  const y = (v: number) => h - 2 - (v / peak) * (h - 6)
  let d = `M0 ${y(data[0] ?? 0)}`
  data.forEach((v, i) => {
    d += ` H${i * step} V${y(v)} H${(i + 1) * step}`
  })
  const bucketDays = Math.round(win.bucket / 86400)
  const unit = bucketDays <= 7 ? 'a week' : `${bucketDays} days`
  return (
    <figure className="barograph">
      <svg viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" role="img" aria-labelledby={id}>
        <title id={id}>{`Commits over time, at most ${peak} in ${unit}`}</title>
        {[0.33, 0.66].map((f) => (
          <line key={f} x1="0" x2={w} y1={h * f} y2={h * f} className="barograph-grid" />
        ))}
        <path d={`${d} V${h} H0 Z`} className="barograph-fill" />
        <path d={d} className="barograph-trace" vectorEffect="non-scaling-stroke" />
        {peak > 0 && <circle cx={(peakAt + 0.5) * step} cy={y(peak)} r="2.2" className="barograph-peak" />}
      </svg>
      <figcaption>
        <span>{month(win.from)}</span>
        <span>
          Peak {num(peak)} commits in {unit}
        </span>
        <span>{month(win.to)}</span>
      </figcaption>
    </figure>
  )
}
