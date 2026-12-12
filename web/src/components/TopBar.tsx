import { Download } from 'lucide-react'
import type { Lens, Report, WindowName } from '../types'
import { HOSTED } from '../lib/hosted'
import type { Settings } from '../lib/model'
import { Mark } from './Glyphs'

const LENSES: { id: Lens; label: string }[] = [
  { id: 'hotspots', label: 'Hotspots' },
  { id: 'coupling', label: 'Coupling' },
  { id: 'knowledge', label: 'Knowledge' },
]
const WINDOWS: { id: WindowName; label: string; long: string }[] = [
  { id: '90d', label: '90 days', long: 'Last 90 days' },
  { id: '1y', label: '1 year', long: 'Last year' },
  { id: 'all', label: 'All', long: 'All history' },
]

interface Props {
  report: Report
  settings: Settings
  onChange: (patch: Partial<Settings>) => void
}

export function TopBar({ report, settings, onChange }: Props) {
  const meta = report.meta
  function download() {
    const url = URL.createObjectURL(new Blob([JSON.stringify(report)], { type: 'application/json' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `strata-${meta.repo.replace('/', '-')}-${meta.head.slice(0, 7)}.json`
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  }
  return (
    <header className="rail">
      <div className="rail-brand">
        {HOSTED ? (
          <a className="rail-home" href="./" aria-label="Strata home">
            <Mark />
            <span className="rail-name">Strata</span>
          </a>
        ) : (
          <>
            <Mark />
            <span className="rail-name">Strata</span>
          </>
        )}
        <span className="rail-repo">
          <span className="rail-repo-name">{meta.repo}</span>
          <code className="rail-head" title={`HEAD ${meta.head}`}>{meta.head.slice(0, 7)}</code>
          {!meta.live && !HOSTED && <span className="rail-snapshot">Snapshot</span>}
        </span>
      </div>

      <nav className="rail-lenses" role="tablist" aria-label="Lens">
        {LENSES.map((l) => (
          <button
            key={l.id}
            role="tab"
            aria-selected={settings.lens === l.id}
            className="rail-tab"
            onClick={() => onChange({ lens: l.id })}
          >
            {l.label}
          </button>
        ))}
      </nav>

      <div className="rail-controls">
        {settings.lens === 'knowledge' ? (
          <span className="rail-note">Ownership uses all history</span>
        ) : (
          <div className="segmented" role="radiogroup" aria-label="Time window">
            {WINDOWS.map((w) => (
              <button
                key={w.id}
                role="radio"
                aria-checked={settings.window === w.id}
                aria-label={w.long}
                className="segment"
                title={w.long}
                onClick={() => onChange({ window: w.id })}
              >
                {w.label}
              </button>
            ))}
          </div>
        )}
        <button
          className="switch"
          role="switch"
          aria-checked={settings.bots}
          onClick={() => onChange({ bots: !settings.bots })}
          title={`${meta.botCommits} commits by bots such as dependabot and renovate`}
        >
          <span className="switch-track" aria-hidden="true">
            <span className="switch-thumb" />
          </span>
          Bot commits
        </button>
        <button className="rail-icon" onClick={download} title="Download the report as JSON" aria-label="Download report">
          <Download size={16} strokeWidth={1.75} />
        </button>
      </div>
    </header>
  )
}
