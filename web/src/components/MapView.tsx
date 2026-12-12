import { useEffect, useMemo, useRef, useState } from 'react'
import { Minimize2 } from 'lucide-react'
import type { Lens } from '../types'
import type { View } from '../lib/model'
import { partner } from '../lib/model'
import { buildTree, layout, type PackNode } from '../lib/tree'
import { heatLevel, heatVar, statusVar } from '../lib/heat'
import { basename, num } from '../lib/format'
import { FrontShape } from './Glyphs'

const SIZE = 1000
const MIN_R = 6 // smallest readable circle radius, in screen pixels

interface Props {
  view: View
  lens: Lens
  selected: number | null
  onSelect: (file: number | null) => void
}

interface Tip {
  x: number
  y: number
  node: PackNode
}

export function MapView({ view, lens, selected, onSelect }: Props) {
  const { report } = view
  const root = useMemo(() => layout(buildTree(report.files, report.meta.repo), SIZE), [report])
  const nodes = useMemo(() => root.descendants(), [root])
  // Warm fronts mark the five highest-ranked files that are heating up.
  const warmFronts = useMemo(() => view.ranked.filter((h) => h.trend === 'warming').slice(0, 5).map((h) => h.file), [view])

  const leafOf = useMemo(() => {
    const m = new Map<number, PackNode>()
    for (const n of root.leaves()) if (n.data.file !== undefined) m.set(n.data.file, n)
    return m
  }, [root])

  const boxRef = useRef<HTMLDivElement>(null)
  const [px, setPx] = useState(600)
  useEffect(() => {
    const el = boxRef.current
    if (!el) return
    const ro = new ResizeObserver(([e]) => e && setPx(Math.min(e.contentRect.width, e.contentRect.height)))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  const [focus, setFocus] = useState<PackNode>(root)
  useEffect(() => setFocus(root), [root])
  const viewBox = useZoom(focus)
  const k = px / viewBox[2] // screen pixels per layout unit

  // When the selected file is too small to see, zoom out from the file to the
  // widest folder in which it is still at least MIN_R pixels, keeping as much
  // context (and as many coupling partners) on screen as possible.
  useEffect(() => {
    if (selected === null) return
    const leaf = leafOf.get(selected)
    if (!leaf || leaf.r * (px / (focus.r * 2)) >= MIN_R) return
    let target = leaf.parent
    while (target?.parent && leaf.r * (px / (target.parent.r * 2)) >= MIN_R) target = target.parent
    if (target) setFocus(target)
  }, [selected]) // eslint-disable-line react-hooks/exhaustive-deps

  const [tip, setTip] = useState<Tip | null>(null)

  const arcs = useMemo(() => {
    if (lens !== 'coupling') return []
    const pairs = selected !== null ? (view.coupling.get(selected) ?? []) : view.win.coupling.slice(0, 80)
    return pairs.flatMap((c) => {
      const a = leafOf.get(c.a)
      const b = leafOf.get(c.b)
      return a && b ? [{ c, a, b }] : []
    })
  }, [lens, selected, view, leafOf])

  const coupledTo = useMemo(() => {
    if (selected === null) return null
    return new Set((view.coupling.get(selected) ?? []).map((c) => partner(c, selected)))
  }, [selected, view])

  function fill(n: PackNode): string {
    const f = n.data.file
    if (f === undefined) return n.depth % 2 ? 'var(--paper-raised)' : 'var(--paper)'
    if (lens === 'knowledge') {
      const o = view.ownership.get(f)
      return o ? statusVar[o.status] : 'var(--heat-0)'
    }
    if (lens === 'coupling') {
      if (coupledTo?.has(f)) return 'var(--tint-3)'
      return view.coupling.has(f) ? 'var(--tint-1)' : 'var(--paper-raised)'
    }
    return heatVar(heatLevel(view.hotspot.get(f)?.revisions ?? 0, view.maxRevisions))
  }

  function onNodeClick(n: PackNode, e: React.MouseEvent) {
    e.stopPropagation()
    if (n.data.file !== undefined) onSelect(n.data.file)
    else if (n !== focus) setFocus(n)
    else if (n.parent) setFocus(n.parent)
  }

  const label = `Map of ${report.files.length} files in ${report.meta.repo}. Use the list beside the map to browse files by keyboard.`

  return (
    <div className="map" ref={boxRef}>
      <svg
        viewBox={viewBox.join(' ')}
        role="img"
        aria-label={label}
        onClick={() => (focus.parent ? setFocus(focus.parent) : onSelect(null))}
        onMouseLeave={() => setTip(null)}
      >
        <defs>
          <pattern id="hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
            <line x1="0" y1="0" x2="0" y2="6" stroke="var(--rail)" strokeWidth="1.6" strokeOpacity="0.7" />
          </pattern>
        </defs>
        {nodes.map((n) => {
          const isFile = n.data.file !== undefined
          const screenR = n.r * k
          if (screenR < 0.6) return null
          const isSel = isFile && n.data.file === selected
          return (
            <g
              key={n.data.path || '/'}
              className={isFile ? 'node node-file' : 'node node-dir'}
              onClick={(e) => onNodeClick(n, e)}
              onMouseMove={(e) => {
                const box = boxRef.current!.getBoundingClientRect()
                setTip({ x: e.clientX - box.left, y: e.clientY - box.top, node: n })
              }}
            >
              <circle
                cx={n.x}
                cy={n.y}
                r={n.r}
                fill={fill(n)}
                className={isSel ? 'is-selected' : undefined}
                stroke={lens === 'knowledge' && isFile && view.ownership.get(n.data.file!)?.status === 'gone' ? 'var(--ink-3)' : undefined}
                strokeWidth={(isSel ? 2.5 : 1) / k}
              />
              {isFile && lens === 'hotspots' && screenR > 7 && <Isobars n={n} level={heatLevel(view.hotspot.get(n.data.file!)?.revisions ?? 0, view.maxRevisions)} k={k} />}
              {isFile && lens === 'knowledge' && view.ownership.get(n.data.file!)?.atRisk && <circle cx={n.x} cy={n.y} r={n.r} fill="url(#hatch)" pointerEvents="none" />}
              {isSel && <circle cx={n.x} cy={n.y} r={n.r + 4 / k} className="selection-ring" strokeWidth={1.25 / k} />}
            </g>
          )
        })}
        {lens === 'hotspots' &&
          warmFronts.map((f) => {
            const n = leafOf.get(f)
            if (!n || n.r * k < 10) return null
            return (
              <g key={`front:${f}`} className="map-front" transform={`translate(${n.x - 11 / k} ${n.y - n.r - 6 / k}) scale(${1 / k})`} pointerEvents="none">
                <FrontShape warm />
              </g>
            )
          })}
        {arcs.map(({ c, a, b }) => {
          const dx = b.x - a.x
          const dy = b.y - a.y
          const cx = (a.x + b.x) / 2 - dy * 0.18
          const cy = (a.y + b.y) / 2 + dx * 0.18
          return (
            <path
              key={`${c.a}-${c.b}`}
              d={`M${a.x} ${a.y} Q${cx} ${cy} ${b.x} ${b.y}`}
              className="arc"
              strokeWidth={(0.75 + c.degree * 2.5) / k}
              strokeOpacity={0.25 + c.degree * 0.6}
            />
          )
        })}
        <Labels nodes={nodes} k={k} focus={focus} dark={(n) => lens === 'hotspots' && heatLevel(view.hotspot.get(n.data.file!)?.revisions ?? 0, view.maxRevisions) >= 4} />
      </svg>

      {focus !== root && (
        <button className="map-zoom-out" onClick={() => setFocus(focus.parent ?? root)}>
          <Minimize2 size={14} strokeWidth={1.75} aria-hidden="true" />
          Zoom out of {focus.data.name}
        </button>
      )}
      {tip && <Tooltip tip={tip} view={view} lens={lens} />}
    </div>
  )
}

/** The signature: concentric isobars inside a file, one per heat level above 1. */
function Isobars({ n, level, k }: { n: PackNode; level: number; k: number }) {
  const rings = []
  for (let i = 1; i < level; i++) {
    const r = n.r * (1 - i * 0.19)
    if (r * k < 2.5) break
    rings.push(<circle key={i} cx={n.x} cy={n.y} r={r} className="isobar" strokeWidth={0.9 / k} />)
  }
  return <g pointerEvents="none">{rings}</g>
}

function Labels({ nodes, k, focus, dark }: { nodes: PackNode[]; k: number; focus: PackNode; dark: (n: PackNode) => boolean }) {
  const out = []
  for (const n of nodes) {
    if (n === focus || n.depth === 0) continue
    const screenR = n.r * k
    if (n.data.file === undefined) {
      if (screenR < 44 || n.depth > focus.depth + 2) continue
      const text = fit(n.data.name, (screenR * 1.4) / 7)
      if (!text) continue
      const size = 11.5 / k
      out.push(
        <text key={`d:${n.data.path}`} x={n.x} y={n.y - n.r + size * 1.6} className="label label-dir" fontSize={size}>
          {text}
        </text>,
      )
    } else if (screenR > 28) {
      const text = fit(n.data.name, (screenR * 1.7) / 6.6)
      if (!text) continue
      const size = 11 / k
      out.push(
        <text key={`f:${n.data.path}`} x={n.x} y={n.y + size * 0.35} className={dark(n) ? 'label label-file label-on-dark' : 'label label-file'} fontSize={size}>
          {text}
        </text>,
      )
    }
  }
  return <g pointerEvents="none">{out}</g>
}

/** The name if it fits, else the name without its extension, else nothing:
 * a cut-off name like "express…" is ambiguous, and hover and the list
 * already name every circle. */
function fit(name: string, chars: number): string | null {
  if (name.length <= chars) return name
  const dot = name.lastIndexOf('.')
  const stem = dot > 0 ? name.slice(0, dot) : name
  return stem.length <= chars ? stem : null
}

function Tooltip({ tip, view, lens }: { tip: Tip; view: View; lens: Lens }) {
  const n = tip.node
  const f = n.data.file
  let body: React.ReactNode
  if (f === undefined) {
    body = (
      <>
        <strong>{n.data.path || view.report.meta.repo}</strong>
        <span>
          {num(n.leaves().length)} files, {num(n.value ?? 0)} lines
        </span>
      </>
    )
  } else {
    const file = view.report.files[f]!
    const h = view.hotspot.get(f)
    const o = view.ownership.get(f)
    body = (
      <>
        <strong>{basename(file.path)}</strong>
        {lens === 'knowledge' && o ? (
          <span>
            {view.report.authors[o.owner]?.name} wrote {Math.round(o.share * 100)}%
          </span>
        ) : lens === 'coupling' ? (
          <span>{num(view.coupling.get(f)?.length ?? 0)} coupled files</span>
        ) : (
          <span>{h ? `${num(h.revisions)} changes, rank ${view.rank.get(f)}` : 'No changes in this window'}</span>
        )}
        <span>{num(file.loc)} lines</span>
      </>
    )
  }
  return (
    <div className="tooltip" style={{ transform: `translate(${tip.x + 14}px, ${tip.y + 14}px)` }} role="presentation">
      {body}
    </div>
  )
}

/** Tweens the SVG viewBox towards a node, easing out. */
function useZoom(target: PackNode): [number, number, number, number] {
  const goal: [number, number, number, number] = [target.x - target.r, target.y - target.r, target.r * 2, target.r * 2]
  const [box, setBox] = useState(goal)
  const boxRef = useRef(box)
  boxRef.current = box
  useEffect(() => {
    const from = boxRef.current
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (reduce) {
      setBox(goal)
      return
    }
    const start = performance.now()
    let raf = 0
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / 420)
      const e = 1 - Math.pow(1 - t, 4)
      setBox(from.map((v, i) => v + (goal[i]! - v) * e) as typeof goal)
      if (t < 1) raf = requestAnimationFrame(tick)
    }
    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [target]) // eslint-disable-line react-hooks/exhaustive-deps
  return box
}
