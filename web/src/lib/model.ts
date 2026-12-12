import type { Coupling, Hotspot, Lens, Ownership, Report, VariantName, Window, WindowName } from '../types'

export interface Settings {
  lens: Lens
  window: WindowName
  bots: boolean
  file: string | null
}

/** Everything the screen needs for one combination of settings. */
export interface View {
  report: Report
  variant: VariantName
  win: Window
  hotspot: Map<number, Hotspot>
  rank: Map<number, number>
  maxRevisions: number
  coupling: Map<number, Coupling[]>
  ownership: Map<number, Ownership>
  recent: (file: number) => number[]
}

export function makeView(report: Report, s: Settings): View {
  const variant: VariantName = s.bots ? 'bots-included' : 'bots-excluded'
  const v = report.variants[variant]
  const win = v.windows[s.window]
  const hotspot = new Map<number, Hotspot>()
  const rank = new Map<number, number>()
  let maxRevisions = 0
  win.hotspots.forEach((h, i) => {
    hotspot.set(h.file, h)
    rank.set(h.file, i + 1)
    maxRevisions = Math.max(maxRevisions, h.revisions)
  })
  const coupling = new Map<number, Coupling[]>()
  for (const c of win.coupling) {
    for (const f of [c.a, c.b]) {
      const list = coupling.get(f)
      if (list) list.push(c)
      else coupling.set(f, [c])
    }
  }
  const ownership = new Map(v.knowledge.files.map((o) => [o.file, o]))
  return {
    report,
    variant,
    win,
    hotspot,
    rank,
    maxRevisions,
    coupling,
    ownership,
    recent: (file) => v.recent[String(file)] ?? [],
  }
}

export const partner = (c: Coupling, file: number) => (c.a === file ? c.b : c.a)

const LENSES: Lens[] = ['hotspots', 'coupling', 'knowledge']
const WINDOWS: WindowName[] = ['90d', '1y', 'all']

/** Settings live in the URL hash so a view can be bookmarked or shared. */
export function readHash(hash: string): Settings {
  const p = new URLSearchParams(hash.replace(/^#/, ''))
  const lens = p.get('lens') as Lens
  const window = p.get('window') as WindowName
  return {
    lens: LENSES.includes(lens) ? lens : 'hotspots',
    window: WINDOWS.includes(window) ? window : '1y',
    bots: p.get('bots') === 'on',
    file: p.get('file'),
  }
}

export function writeHash(s: Settings): string {
  const p = new URLSearchParams({ lens: s.lens, window: s.window })
  if (s.bots) p.set('bots', 'on')
  if (s.file) p.set('file', s.file)
  return `#${p.toString()}`
}
