import type { Settings, View } from '../lib/model'
import { num, plural, span } from '../lib/format'
import { Barograph } from './Barograph'

export function Summary({ view, settings }: { view: View; settings: Settings }) {
  const { report } = view
  const v = report.variants[view.variant]
  const k = v.knowledge
  // Ownership is computed over all history, so in that lens the figures are too.
  const frame = settings.lens === 'knowledge' ? 'all' : settings.window
  const win = frame === settings.window ? view.win : v.windows.all
  const windowText = frame === 'all' ? `over ${span(report.meta.firstTime, report.meta.headTime)}` : frame === '1y' ? 'in the last year' : 'in the last 90 days'
  return (
    <section className="summary" aria-label="Summary">
      <dl className="figures">
        <div>
          <dt>Commits {windowText}</dt>
          <dd>{num(win.commits)}</dd>
        </div>
        <div>
          <dt>Files changed</dt>
          <dd>
            {num(win.hotspots.length)}
            <span className="figure-of"> of {num(report.files.length)}</span>
          </dd>
        </div>
        {settings.lens === 'knowledge' ? (
          <div>
            <dt>At-risk files</dt>
            <dd>{num(k.files.filter((o) => o.atRisk).length)}</dd>
          </div>
        ) : (
          <div>
            <dt>Coupled pairs</dt>
            <dd>{num(win.coupling.length)}</dd>
          </div>
        )}
        <div>
          <dt>Bus factor</dt>
          <dd>{k.busFactor}</dd>
        </div>
      </dl>
      <Barograph win={win} />
      <p className="summary-note">
        {settings.bots
          ? `Including ${plural(report.meta.botCommits, 'bot commit')}.`
          : report.meta.botCommits > 0
            ? `${plural(report.meta.botCommits, 'bot commit')} hidden.`
            : 'No bot commits found.'}
        {report.meta.truncated && ` History capped at the newest ${num(report.meta.commits)} commits.`}
      </p>
    </section>
  )
}
