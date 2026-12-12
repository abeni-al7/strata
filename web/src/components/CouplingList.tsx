import type { Settings, View } from '../lib/model'
import { num, pct } from '../lib/format'
import { PathLabel } from './Glyphs'
import { EmptyWindow } from './Empty'

const SHOWN = 40

export function CouplingList({ view, settings, onSelect, onChange }: { view: View; settings: Settings; onSelect: (f: number) => void; onChange: (p: Partial<Settings>) => void }) {
  const rows = view.win.coupling.slice(0, SHOWN)
  const files = view.report.files
  return (
    <section className="panel" aria-labelledby="cp-title">
      <header className="panel-head">
        <h2 id="cp-title">Change coupling</h2>
        <p>Pairs of files that keep changing in the same commits. Pairs in different folders often point at a dependency nobody wrote down.</p>
      </header>
      {view.win.commits === 0 ? (
        <EmptyWindow settings={settings} onChange={onChange} />
      ) : rows.length === 0 ? (
        <div className="empty">
          <p>No pair of files changed together in three or more commits in this window.</p>
        </div>
      ) : (
        <ol className="rows">
          {rows.map((c) => {
            const split = dir(files[c.a]!.path) !== dir(files[c.b]!.path)
            return (
              <li key={`${c.a}-${c.b}`}>
                <button className="row row-pair" onClick={() => onSelect(c.a)}>
                  <span className="pair-paths">
                    <PathLabel path={files[c.a]!.path} />
                    <PathLabel path={files[c.b]!.path} />
                  </span>
                  <span className="pair-meta">
                    <span className="meter" aria-hidden="true">
                      <span style={{ width: pct(c.degree) }} />
                    </span>
                    <span className="row-num">{pct(c.degree)}</span>
                    <span className="pair-shared">
                      {num(c.shared)} shared commits{split && <span className="pair-split">, across folders</span>}
                    </span>
                  </span>
                </button>
              </li>
            )
          })}
        </ol>
      )}
    </section>
  )
}

const dir = (p: string) => p.slice(0, Math.max(0, p.lastIndexOf('/')))
