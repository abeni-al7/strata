import type { Settings, View } from '../lib/model'
import { heatLevel, heatVar } from '../lib/heat'
import { num } from '../lib/format'
import { useFlip } from '../lib/useFlip'
import { PathLabel, TrendGlyph } from './Glyphs'
import { EmptyWindow } from './Empty'

const SHOWN = 40

export function HotspotList({ view, settings, onSelect, onChange }: { view: View; settings: Settings; onSelect: (f: number) => void; onChange: (p: Partial<Settings>) => void }) {
  const rows = view.win.hotspots.slice(0, SHOWN)
  const ref = useFlip(rows.map((h) => h.file).join(','))
  return (
    <section className="panel" aria-labelledby="hs-title">
      <header className="panel-head">
        <h2 id="hs-title">Hotspots</h2>
        <p>Files changed most often, weighted by how complex they are. The top of this list is where refactoring pays off first.</p>
      </header>
      {rows.length === 0 ? (
        <EmptyWindow settings={settings} onChange={onChange} />
      ) : (
        <>
          <div className="table-head" aria-hidden="true">
            <span>File</span>
            <span>Changes</span>
          </div>
          <ol className="rows" ref={ref}>
            {rows.map((h, i) => {
              const file = view.report.files[h.file]!
              const level = heatLevel(h.revisions, view.maxRevisions)
              return (
                <li key={h.file} data-key={h.file}>
                  <button className="row" onClick={() => onSelect(h.file)}>
                    <span className="row-rank">{i + 1}</span>
                    <span className="swatch" style={{ background: heatVar(level) }} aria-hidden="true" />
                    <PathLabel path={file.path} />
                    <TrendGlyph trend={h.trend} />
                    <span className="row-num">{num(h.revisions)}</span>
                  </button>
                </li>
              )
            })}
          </ol>
          {view.win.hotspots.length > SHOWN && <p className="panel-foot">Showing the top {SHOWN} of {num(view.win.hotspots.length)} changed files.</p>}
        </>
      )}
    </section>
  )
}
