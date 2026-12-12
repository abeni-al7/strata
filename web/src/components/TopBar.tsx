import { Download } from 'lucide-react'
import type { Lens, Meta, WindowName } from '../types'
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
  meta: Meta
  settings: Settings
  onChange: (patch: Partial<Settings>) => void
}

export function TopBar({ meta, settings, onChange }: Props) {
  return (
    <header className="rail">
      <div className="rail-brand">
        <Mark />
        <span className="rail-name">Strata</span>
        <span className="rail-repo">
          <span className="rail-repo-name">{meta.repo}</span>
          <code className="rail-head" title={`HEAD ${meta.head}`}>{meta.head.slice(0, 7)}</code>
          {!meta.live && <span className="rail-snapshot">Snapshot</span>}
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
        <div className="segmented" role="radiogroup" aria-label="Time window">
          {WINDOWS.map((w) => (
            <button
              key={w.id}
              role="radio"
              aria-checked={settings.window === w.id}
              aria-label={w.long}
              className="segment"
              disabled={settings.lens === 'knowledge'}
              title={settings.lens === 'knowledge' ? 'Knowledge always uses all history' : w.long}
              onClick={() => onChange({ window: w.id })}
            >
              {w.label}
            </button>
          ))}
        </div>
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
        <a className="rail-icon" href="report.json" download={`strata-${meta.repo}.json`} title="Download report.json" aria-label="Download report">
          <Download size={16} strokeWidth={1.75} />
        </a>
      </div>
    </header>
  )
}
