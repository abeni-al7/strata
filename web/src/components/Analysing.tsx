import { useEffect, useState } from 'react'
import type { Progress } from '../lib/hosted'
import { Mark } from './Glyphs'

export function Analysing({ repo, progress }: { repo: string; progress: Progress | null }) {
  const [seconds, setSeconds] = useState(0)
  useEffect(() => {
    const t = setInterval(() => setSeconds((s) => s + 1), 1000)
    return () => clearInterval(t)
  }, [])
  const steps = [
    { label: progress?.status === 'queued' ? `Waiting in line, position ${progress.position}` : 'Request accepted', done: progress?.status === 'running' },
    { label: 'Cloning and reading the history', done: false, active: progress?.status === 'running' },
    { label: 'Measuring files and building the map', done: false },
  ]
  return (
    <div className="state-screen" aria-busy="true" aria-live="polite">
      <Mark size={40} />
      <h1>
        Analysing <code>{repo}</code>
      </h1>
      <ol className="steps">
        {steps.map((s, i) => (
          <li key={i} className={s.done ? 'is-done' : s.active || (i === 0 && !s.done) ? 'is-active' : ''}>
            {s.label}
          </li>
        ))}
      </ol>
      <p className="panel-hint">{seconds}s elapsed. Large histories can take up to a minute.</p>
    </div>
  )
}
