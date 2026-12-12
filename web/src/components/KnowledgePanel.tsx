import type { View } from '../lib/model'
import { num, pct, span } from '../lib/format'
import { statusLabel, statusVar } from '../lib/heat'
import { PathLabel } from './Glyphs'

export function KnowledgePanel({ view, onSelect }: { view: View; onSelect: (f: number) => void }) {
  const { report } = view
  const k = report.variants[view.variant].knowledge
  const head = report.meta.headTime
  const names = k.busFactorAuthors.map((a) => report.authors[a]?.name ?? 'unknown')
  const QUIET = 90 * 86400
  const allQuiet = k.busFactorAuthors.length > 0 && k.busFactorAuthors.every((a) => head - (report.authors[a]?.lastActive ?? 0) > QUIET)
  const atRisk = k.files
    .filter((o) => o.atRisk)
    .sort((a, b) => (report.files[b.file]?.complexity ?? 0) - (report.files[a.file]?.complexity ?? 0))
    .slice(0, 30)

  const owned = new Map<number, number>()
  for (const o of k.files) owned.set(o.owner, (owned.get(o.owner) ?? 0) + 1)
  const owners = [...owned.entries()].sort((a, b) => b[1] - a[1]).slice(0, 8)

  return (
    <section className="panel" aria-labelledby="kn-title">
      <header className="panel-head">
        <h2 id="kn-title">Knowledge</h2>
        <p>Who wrote each file over all history, and whether they are still committing.</p>
      </header>

      <div className="bus">
        <p className="bus-figure">
          Bus factor <strong>{k.busFactor}</strong>
        </p>
        <p className="bus-text">
          {k.busFactor === 0
            ? 'Not enough history to tell.'
            : allQuiet
              ? `${joinNames(names)} ${names.length === 1 ? 'has' : names.length === 2 ? 'have both' : 'have all'} been quiet for over 90 days, so more than half of the files already have no active author who wrote a real share of them.`
              : `If ${joinNames(names)} stopped contributing, more than half of the files would have nobody who wrote a real share of them.`}
        </p>
      </div>

      <div className="legend legend-own" aria-label="Map key">
        {(['active', 'quiet', 'gone'] as const).map((s) => (
          <span key={s} className="legend-item">
            <span className="swatch" style={{ background: statusVar[s] }} aria-hidden="true" />
            {statusLabel[s]}
          </span>
        ))}
        <span className="legend-item">
          <span className="swatch swatch-hatch" aria-hidden="true" />
          At risk
        </span>
      </div>

      <h3 className="panel-sub">At-risk files</h3>
      <p className="panel-hint">One author wrote 75% or more, and they have been quiet for over 90 days. Most complex first.</p>
      {atRisk.length === 0 ? (
        <div className="empty">
          <p>No file is mostly written by someone who has gone quiet.</p>
        </div>
      ) : (
        <ol className="rows">
          {atRisk.map((o) => {
            const a = report.authors[o.owner]
            return (
              <li key={o.file}>
                <button className="row row-risk" onClick={() => onSelect(o.file)}>
                  <PathLabel path={report.files[o.file]!.path} />
                  <span className="risk-meta">
                    {a?.name}, {pct(o.share)}, last seen {span(a?.lastActive ?? head, head)} ago
                  </span>
                </button>
              </li>
            )
          })}
        </ol>
      )}

      <h3 className="panel-sub">Main owners</h3>
      <table className="table">
        <thead>
          <tr>
            <th scope="col">Author</th>
            <th scope="col" className="num">Files owned</th>
            <th scope="col" className="num">Last commit</th>
          </tr>
        </thead>
        <tbody>
          {owners.map(([id, n]) => {
            const a = report.authors[id]!
            const idle = head - a.lastActive
            const status = idle <= 90 * 86400 ? 'active' : idle <= 365 * 86400 ? 'quiet' : 'gone'
            return (
              <tr key={id}>
                <td>
                  <span className="dot" style={{ background: statusVar[status] }} aria-hidden="true" />
                  {a.name}
                </td>
                <td className="num">{num(n)}</td>
                <td className="num">{idle < 86400 ? 'today' : `${span(a.lastActive, head)} ago`}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </section>
  )
}

function joinNames(names: string[]) {
  if (names.length <= 1) return names[0] ?? ''
  return `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}`
}
