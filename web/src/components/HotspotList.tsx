import { useState } from 'react'
import type { Settings, View } from '../lib/model'
import { heatLevel, heatVar } from '../lib/heat'
import { num, plural } from '../lib/format'
import { useFlip } from '../lib/useFlip'
import { PathLabel, TrendGlyph } from './Glyphs'
import { EmptyWindow } from './Empty'

const SHOWN = 40
/** On narrow screens the list sits above the map, so it starts short. */
const SHORT = 5

export function HotspotList({ view, settings, onSelect, onChange }: { view: View; settings: Settings; onSelect: (f: number) => void; onChange: (p: Partial<Settings>) => void }) {
  const [expanded, setExpanded] = useState(false)
  const rows = view.ranked.slice(0, SHOWN)
  const ref = useFlip(rows.map((h) => h.file).join(','))
  return (
    <section className="panel" aria-labelledby="hs-title">
      <header className="panel-head">
        <h2 id="hs-title">Hotspots</h2>
        <p>Code that changes often and is complex, scored so the top file is 1.00. The top of this list is where refactoring pays off first.</p>
      </header>
      {rows.length === 0 ? (
        <EmptyWindow settings={settings} onChange={onChange} />
      ) : (
        <>
          <div className="table-head table-head-hotspots" aria-hidden="true">
            <span>File</span>
            <span>Trend</span>
            <span>Score</span>
            <span>Changes</span>
          </div>
          <ol className={expanded ? 'rows rows-hotspots is-expanded' : 'rows rows-hotspots'} ref={ref}>
            {rows.map((h, i) => {
              const file = view.report.files[h.file]!
              const level = heatLevel(h.revisions, view.maxRevisions)
              return (
                <li key={h.file} data-key={h.file}>
                  <button className="row" onClick={() => onSelect(h.file)}>
                    <span className="row-rank">{i + 1}</span>
                    <span className="swatch" style={{ background: heatVar(level) }} aria-hidden="true" />
                    <PathLabel path={file.path} />
                    <span className="row-trend">
                      <TrendGlyph trend={h.trend} />
                    </span>
                    <span className="row-num row-score">
                      <span className="sr-only">score </span>
                      {(h.score / view.maxScore).toFixed(2)}
                    </span>
                    <span className="row-num row-sub">
                      {num(h.revisions)}
                      <span className="sr-only"> changes</span>
                    </span>
                  </button>
                </li>
              )
            })}
          </ol>
          {rows.length > SHORT && (
            <button className="link rows-more" onClick={() => setExpanded((e) => !e)} aria-expanded={expanded}>
              {expanded ? 'Show the top 5' : `Show all ${rows.length}`}
            </button>
          )}
          <p className="panel-foot">
            {view.ranked.length > SHOWN && `Showing the top ${SHOWN} of ${num(view.ranked.length)} changed code files. `}
            {view.unranked > 0 && `${plural(view.unranked, 'docs, config or manifest file')} changed too; they are on the map but not ranked.`}
          </p>
        </>
      )}
    </section>
  )
}
