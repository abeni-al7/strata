import { useEffect, useRef, useState } from 'react'
import { KeyRound } from 'lucide-react'
import type { Settings, View } from '../lib/model'
import { partner } from '../lib/model'
import { date } from '../lib/format'
import { explain, GeminiError, loadKey, saveKey } from '../lib/gemini'

interface Props {
  view: View
  settings: Settings
  file: number
  source: string | null
}

type State = { status: 'idle' } | { status: 'loading'; text: string } | { status: 'done'; text: string } | { status: 'error'; message: string }

export function Explain({ view, settings, file, source }: Props) {
  const [{ key, remembered }, setKeyState] = useState(loadKey)
  const [draft, setDraft] = useState('')
  const [remember, setRemember] = useState(false)
  const [includeSource, setIncludeSource] = useState(true)
  const [state, setState] = useState<State>({ status: 'idle' })
  const abort = useRef<AbortController | null>(null)

  useEffect(() => {
    abort.current?.abort()
    setState({ status: 'idle' })
  }, [file, settings.window, settings.bots])

  function onSaveKey(e: React.FormEvent) {
    e.preventDefault()
    const k = draft.trim()
    if (!k) return
    saveKey(k, remember)
    setKeyState({ key: k, remembered: remember })
    setDraft('')
  }

  function forget() {
    saveKey('', false)
    setKeyState({ key: '', remembered: false })
    setState({ status: 'idle' })
  }

  async function run() {
    abort.current?.abort()
    const ctl = new AbortController()
    abort.current = ctl
    setState({ status: 'loading', text: '' })
    try {
      const prompt = buildPrompt(view, settings, file, includeSource ? source : null)
      const text = await explain(key, prompt, (t) => setState({ status: 'loading', text: t }), ctl.signal)
      setState({ status: 'done', text })
    } catch (e) {
      if ((e as Error).name === 'AbortError') return
      setState({ status: 'error', message: e instanceof GeminiError ? e.message : 'Something went wrong. Try again.' })
    }
  }

  return (
    <section className="explain" aria-labelledby="ex-title">
      <h3 id="ex-title" className="panel-sub">
        Explain with Gemini
      </h3>
      {!key ? (
        <form className="key-form" onSubmit={onSaveKey}>
          <p className="panel-hint">
            Uses your own Gemini API key (model: Gemini Flash-Lite). Requests go from this browser straight to Google; Strata never sees the key. Get one at{' '}
            <a href="https://aistudio.google.com/apikey" target="_blank" rel="noreferrer">
              Google AI Studio
            </a>
            .
          </p>
          <label className="field">
            <span>API key</span>
            <input type="password" autoComplete="off" spellCheck={false} value={draft} onChange={(e) => setDraft(e.target.value)} placeholder="AIza…" />
          </label>
          <label className="check">
            <input type="checkbox" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
            Remember on this device
          </label>
          <button className="button" type="submit" disabled={!draft.trim()}>
            <KeyRound size={14} strokeWidth={1.75} aria-hidden="true" />
            Save key
          </button>
        </form>
      ) : (
        <>
          {source && (
            <label className="check">
              <input type="checkbox" checked={includeSource} onChange={(e) => setIncludeSource(e.target.checked)} />
              Include the first 300 lines of source
            </label>
          )}
          <div className="explain-actions">
            <button className="button button-primary" onClick={run} disabled={state.status === 'loading'}>
              {state.status === 'loading' ? 'Explaining…' : state.status === 'done' ? 'Explain again' : 'Explain this file'}
            </button>
            <button className="link" onClick={forget}>
              Forget key{remembered ? ' on this device' : ''}
            </button>
          </div>
          <div aria-live="polite" aria-busy={state.status === 'loading'}>
            {state.status === 'loading' && state.text && <Prose text={state.text} />}
            {state.status === 'loading' && !state.text && (
              <div className="skeleton" aria-label="Waiting for Gemini">
                <span />
                <span />
                <span />
              </div>
            )}
            {state.status === 'error' && <p className="error">{state.message}</p>}
            {state.status === 'done' && <Prose text={state.text} />}
          </div>
        </>
      )}
    </section>
  )
}

/** Renders Gemini's plain-text-with-markdown answer as paragraphs and lists. */
function Prose({ text }: { text: string }) {
  const blocks = text.split(/\n{2,}/)
  return (
    <div className="prose">
      {blocks.map((b, i) => {
        const lines = b.split('\n').filter(Boolean)
        if (lines.length > 0 && lines.every((l) => /^\s*([-*]|\d+\.)\s/.test(l))) {
          return (
            <ul key={i}>
              {lines.map((l, j) => (
                <li key={j}>{clean(l.replace(/^\s*([-*]|\d+\.)\s+/, ''))}</li>
              ))}
            </ul>
          )
        }
        return <p key={i}>{clean(b.replace(/\n/g, ' '))}</p>
      })}
    </div>
  )
}

const clean = (s: string) => s.replace(/\*\*(.+?)\*\*/g, '$1').replace(/^#+\s*/, '').replace(/`([^`]+)`/g, '$1')

function buildPrompt(view: View, settings: Settings, file: number, source: string | null): string {
  const { report } = view
  const info = report.files[file]!
  const h = view.hotspot.get(file)
  const o = view.ownership.get(file)
  const partners = (view.coupling.get(file) ?? []).slice(0, 6).map((c) => `${report.files[partner(c, file)]!.path} (${Math.round(c.degree * 100)}% of changes, ${c.shared} shared commits)`)
  const commits = view.recent(file).map((i) => {
    const c = report.commits[i]!
    return `- ${date(c.time)}: ${c.subject}`
  })
  const windowName = { '90d': 'the last 90 days', '1y': 'the last year', all: 'all history' }[settings.window]
  return [
    'You are helping a senior engineer decide whether to refactor a file, using evidence from git history.',
    'Explain in under 180 words why this file is or is not a refactoring priority, what the coupling suggests, and one concrete first step.',
    'Be specific to the evidence. Plain prose, no headings, at most one short list.',
    '',
    `Repository: ${report.meta.repo}`,
    `File: ${info.path}`,
    `Window: ${windowName}`,
    `Changes in window: ${h?.revisions ?? 0}; hotspot rank ${view.rank.get(file) ?? 'n/a'} of ${view.win.hotspots.length}; trend ${h?.trend ?? 'n/a'}`,
    `Size: ${info.loc} lines, indentation complexity ${info.complexity}`,
    `Authors in window: ${h?.authors ?? 0}`,
    o ? `Main author wrote ${Math.round(o.share * 100)}% of all added lines; their status: ${o.status}` : '',
    partners.length ? `Changes together with:\n${partners.map((p) => `- ${p}`).join('\n')}` : 'No strong change coupling.',
    commits.length ? `Recent commit messages:\n${commits.join('\n')}` : '',
    source ? `First lines of the file:\n\`\`\`\n${source}\n\`\`\`` : '',
  ]
    .filter(Boolean)
    .join('\n')
}
