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
  /** Hotspots that are code, in score order. Docs, manifests and config
   * still appear on the map but are not refactoring targets. */
  ranked: Hotspot[]
  unranked: number
  rank: Map<number, number>
  maxScore: number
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
  const ranked: Hotspot[] = []
  for (const h of win.hotspots) {
    hotspot.set(h.file, h)
    maxRevisions = Math.max(maxRevisions, h.revisions)
    if (isCode(report.files[h.file]!.path)) {
      ranked.push(h)
      rank.set(h.file, ranked.length)
    }
  }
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
    ranked,
    unranked: win.hotspots.length - ranked.length,
    rank,
    maxScore: ranked[0]?.score ?? 1,
    maxRevisions,
    coupling,
    ownership,
    recent: (file) => v.recent[String(file)] ?? [],
  }
}

const NOT_CODE = /\.(md|mdx|markdown|rst|txt|adoc|json|jsonc|ya?ml|toml|ini|cfg|conf|lock|csv|svg|xml)$|(^|\/)(LICEN[CS]E|COPYING|\.[^/]+)$/i

/** Whether a path is code someone would refactor, as opposed to docs,
 * manifests, config or dotfiles. */
export function isCode(path: string): boolean {
  return !NOT_CODE.test(path)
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
