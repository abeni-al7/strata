import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import type { Report } from './types'
import { makeView, readHash, writeHash, type Settings } from './lib/model'
import { TopBar } from './components/TopBar'
import { Summary } from './components/Summary'
import { MapView } from './components/MapView'
import { Legend } from './components/Legend'
import { HotspotList } from './components/HotspotList'
import { CouplingList } from './components/CouplingList'
import { KnowledgePanel } from './components/KnowledgePanel'
import { Inspector } from './components/Inspector'
import { Mark } from './components/Glyphs'
import { Landing } from './components/Landing'
import { Analysing } from './components/Analysing'
import { HOSTED, loadHosted, repoFromLocation, type Progress } from './lib/hosted'

type Load = { status: 'loading' } | { status: 'error'; message: string } | { status: 'ready'; report: Report }

export function App() {
  if (!HOSTED) return <LocalApp />
  const repo = repoFromLocation()
  return repo ? <HostedApp repo={repo} /> : <Landing />
}

function HostedApp({ repo }: { repo: string }) {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  const [progress, setProgress] = useState<Progress | null>(null)
  useEffect(() => {
    const ctl = new AbortController()
    loadHosted(repo, setProgress, ctl.signal)
      .then((report) => setLoad({ status: 'ready', report }))
      .catch((e: Error) => e.name !== 'AbortError' && setLoad({ status: 'error', message: e.message }))
    return () => ctl.abort()
  }, [repo])
  if (load.status === 'loading') return <Analysing repo={repo} progress={progress} />
  if (load.status === 'error') return <LoadError message={load.message} hosted />
  return <Workspace report={load.report} />
}

function LocalApp() {
  const [load, setLoad] = useState<Load>({ status: 'loading' })
  useEffect(() => {
    fetch('report.json')
      .then((r) => {
        if (!r.ok) throw new Error(`report.json returned ${r.status}`)
        return r.json() as Promise<Report>
      })
      .then((report) => setLoad({ status: 'ready', report }))
      .catch((e: Error) => setLoad({ status: 'error', message: e.message }))
  }, [])

  if (load.status === 'loading') return <Loading />
  if (load.status === 'error') return <LoadError message={load.message} />
  return <Workspace report={load.report} />
}

const subscribe = (cb: () => void) => {
  window.addEventListener('hashchange', cb)
  return () => window.removeEventListener('hashchange', cb)
}

function Workspace({ report }: { report: Report }) {
  const hash = useSyncExternalStore(subscribe, () => window.location.hash)
  const settings = useMemo(() => readHash(hash), [hash])
  const view = useMemo(() => makeView(report, settings), [report, settings])

  const fileIndex = useMemo(() => new Map(report.files.map((f, i) => [f.path, i])), [report])
  const selected = settings.file !== null ? (fileIndex.get(settings.file) ?? null) : null

  const update = useCallback(
    (patch: Partial<Settings>) => {
      const next = writeHash({ ...readHash(window.location.hash), ...patch })
      // Selecting a file is a navigation step the back button should undo.
      if ('file' in patch) window.location.hash = next
      else {
        history.replaceState(null, '', next)
        window.dispatchEvent(new HashChangeEvent('hashchange'))
      }
    },
    [],
  )
  const select = useCallback((f: number | null) => update({ file: f === null ? null : report.files[f]!.path }), [update, report])

  useEffect(() => {
    document.title = `${report.meta.repo}, Strata`
  }, [report])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && settings.file) select(null)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [settings.file, select])

  // On one-column layouts the inspector opens away from the map, so bring it
  // into view and move focus to its heading. Not on first load.
  const sideRef = useRef<HTMLElement>(null)
  const firstSelection = useRef(true)
  useEffect(() => {
    if (firstSelection.current) {
      firstSelection.current = false
      return
    }
    if (selected === null || !window.matchMedia('(max-width: 900px)').matches) return
    const side = sideRef.current
    const heading = side?.querySelector<HTMLElement>('h2')
    if (!side || !heading) return
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    side.scrollIntoView({ block: 'start', behavior: reduce ? 'auto' : 'smooth' })
    heading.tabIndex = -1
    heading.focus({ preventScroll: true })
  }, [selected])

  return (
    <div className="app">
      <TopBar report={report} settings={settings} onChange={update} />
      <main className="workspace">
        <section className="chart" aria-label="Repository map">
          <Summary view={view} settings={settings} />
          <MapView view={view} lens={settings.lens} selected={selected} onSelect={select} />
          <Legend lens={settings.lens} maxRevisions={view.maxRevisions} />
        </section>
        <aside className="side" ref={sideRef}>
          {selected !== null ? (
            <Inspector key={selected} view={view} settings={settings} file={selected} onSelect={select} />
          ) : settings.lens === 'coupling' ? (
            <CouplingList view={view} settings={settings} onSelect={select} onChange={update} />
          ) : settings.lens === 'knowledge' ? (
            <KnowledgePanel view={view} onSelect={select} />
          ) : (
            <HotspotList view={view} settings={settings} onSelect={select} onChange={update} />
          )}
        </aside>
      </main>
    </div>
  )
}

function Loading() {
  return (
    <div className="state-screen" aria-busy="true">
      <Mark size={40} />
      <p>Loading the report</p>
    </div>
  )
}

function LoadError({ message, hosted = false }: { message: string; hosted?: boolean }) {
  return (
    <div className="state-screen">
      <Mark size={40} />
      <h1>{hosted ? 'This repository could not be analysed' : 'The report could not be loaded'}</h1>
      <p>{hosted ? message : `${message}. If you started Strata from a terminal, check that it is still running, then reload this page.`}</p>
      <div className="state-actions">
        <button className="button" onClick={() => window.location.reload()}>
          Try again
        </button>
        {hosted && (
          <a className="button" href="./">
            Choose another repository
          </a>
        )}
      </div>
    </div>
  )
}
