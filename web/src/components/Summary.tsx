import type { Settings, View } from '../lib/model'
import { num, plural, span } from '../lib/format'
import { Barograph } from './Barograph'

export function Summary({ view, settings }: { view: View; settings: Settings }) {
  const { win, report } = view
  const k = report.variants[view.variant].knowledge
  const windowText = settings.window === 'all' ? `over ${span(report.meta.firstTime, report.meta.headTime)}` : settings.window === '1y' ? 'in the last year' : 'in the last 90 days'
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
        <div>
          <dt>Coupled pairs</dt>
          <dd>{num(win.coupling.length)}</dd>
        </div>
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
