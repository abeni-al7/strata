import type { Settings } from '../lib/model'

export function EmptyWindow({ settings, onChange }: { settings: Settings; onChange: (p: Partial<Settings>) => void }) {
  const wider = settings.window === '90d' ? '1y' : 'all'
  return (
    <div className="empty">
      <p>No commits in this window{settings.bots ? '' : ' once bot commits are hidden'}.</p>
      {settings.window !== 'all' && (
        <button className="button" onClick={() => onChange({ window: wider })}>
          Show {wider === '1y' ? 'the last year' : 'all history'}
        </button>
      )}
    </div>
  )
}
