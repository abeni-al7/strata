import { useEffect, useState } from 'react'
import { ArrowLeft } from 'lucide-react'
import type { Settings, View } from '../lib/model'
import { partner } from '../lib/model'
import { date, num, pct, span } from '../lib/format'
import { statusLabel, statusVar } from '../lib/heat'
import { PathLabel, TrendGlyph } from './Glyphs'
import { Explain } from './Explain'

interface Props {
  view: View
  settings: Settings
  file: number
  onSelect: (f: number | null) => void
}

export function Inspector({ view, settings, file, onSelect }: Props) {
  const { report } = view
  const info = report.files[file]!
  const h = view.hotspot.get(file)
  const o = view.ownership.get(file)
  const partners = (view.coupling.get(file) ?? []).slice().sort((a, b) => b.degree - a.degree)
  const recent = view.recent(file).map((i) => report.commits[i]!).filter(Boolean)
  const head = report.meta.headTime
  const source = useSource(report.meta.live ? info.path : null)

  return (
    <section className="panel inspector" aria-labelledby="in-title">
      <button className="back" onClick={() => onSelect(null)}>
        <ArrowLeft size={14} strokeWidth={1.75} aria-hidden="true" />
        All {settings.lens === 'hotspots' ? 'hotspots' : settings.lens === 'coupling' ? 'pairs' : 'owners'}
      </button>
      <h2 id="in-title" className="inspector-title">
        <PathLabel path={info.path} />
      </h2>

      <dl className="facts">
        <div>
          <dt>Changes</dt>
          <dd>{num(h?.revisions ?? 0)}</dd>
        </div>
        <div>
          <dt>Hotspot rank</dt>
          <dd>{h ? num(view.rank.get(file)!) : 'none'}</dd>
        </div>
        <div>
          <dt>Complexity</dt>
          <dd>{num(info.complexity)}</dd>
        </div>
        <div>
          <dt>Lines</dt>
          <dd>{num(info.loc)}</dd>
        </div>
        <div>
          <dt>Authors</dt>
          <dd>{num(h?.authors ?? 0)}</dd>
        </div>
        <div>
          <dt>Trend</dt>
          <dd>{h ? <TrendGlyph trend={h.trend} withLabel /> : 'none'}</dd>
        </div>
      </dl>
      <p className="panel-hint">
        {h ? `Last changed ${date(h.lastChanged)}. +${num(h.added)} / −${num(h.deleted)} lines in this window.` : 'Not changed in this window.'}
      </p>

      <h3 className="panel-sub">Changes together with</h3>
      {partners.length === 0 ? (
        <p className="panel-hint">No file changes with this one often enough to count: a partner needs at least 3 shared commits and 30% of the pair's changes.</p>
      ) : (
        <ol className="rows rows-compact">
          {partners.slice(0, 8).map((c) => {
            const p = partner(c, file)
            return (
              <li key={p}>
                <button className="row row-partner" onClick={() => onSelect(p)}>
                  <PathLabel path={report.files[p]!.path} />
                  <span className="meter" aria-hidden="true">
                    <span style={{ width: pct(c.degree) }} />
                  </span>
                  <span className="row-num">{pct(c.degree)}</span>
                </button>
              </li>
            )
          })}
        </ol>
      )}

      <h3 className="panel-sub">Ownership</h3>
      {o ? (
        <p className="owner">
          <span className="dot" style={{ background: statusVar[o.status] }} aria-hidden="true" />
          <span>
            <strong>{report.authors[o.owner]?.name}</strong> added {pct(o.share)} of the lines. {statusLabel[o.status]}, last commit {span(report.authors[o.owner]?.lastActive ?? head, head)} before HEAD.{' '}
            {o.knowers > 1 ? `${o.knowers} people wrote a real share of it.` : 'Nobody else wrote a real share of it.'}
          </span>
        </p>
      ) : (
        <p className="panel-hint">No ownership data.</p>
      )}

      <h3 className="panel-sub">Recent commits</h3>
      <ol className="commits">
        {recent.map((c) => (
          <li key={c.hash}>
            <code>{c.hash.slice(0, 7)}</code>
            <span className="commit-subject">{c.subject}</span>
            <span className="commit-meta">
              {report.authors[c.author]?.name}, {date(c.time)}
            </span>
          </li>
        ))}
      </ol>

      {source.text && (
        <details className="source">
          <summary>Source, first {source.text.split('\n').length - 1} lines</summary>
          <pre>
            <code>{source.text}</code>
          </pre>
        </details>
      )}

      <Explain view={view} settings={settings} file={file} source={source.text} />
    </section>
  )
}

function useSource(path: string | null) {
  const [state, setState] = useState<{ path: string | null; text: string | null }>({ path: null, text: null })
  useEffect(() => {
    if (!path) return
    const ctl = new AbortController()
    fetch(`api/source?path=${encodeURIComponent(path)}`, { signal: ctl.signal })
      .then((r) => (r.ok ? r.json() : null))
      .then((body) => setState({ path, text: body?.text ?? null }))
      .catch(() => {})
    return () => ctl.abort()
  }, [path])
  return state.path === path ? state : { path, text: null }
}
