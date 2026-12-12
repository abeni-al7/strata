import { useEffect, useMemo, useState } from 'react'
import { ArrowRight, GitBranch } from 'lucide-react'
import type { Report } from '../types'
import { FEATURED, parseRepo } from '../lib/hosted'
import { makeView } from '../lib/model'
import { Mark } from './Glyphs'
import { MapView } from './MapView'
import { Legend } from './Legend'

const SOURCE = 'https://github.com/abeni-al7/cool-proj/tree/main/projects/strata'

export function Landing() {
  const [input, setInput] = useState('')
  const [error, setError] = useState('')
  const [preview, setPreview] = useState<Report | null>(null)

  useEffect(() => {
    fetch('snapshots/expressjs__express.json')
      .then((r) => (r.ok ? r.json() : null))
      .then(setPreview)
      .catch(() => {})
  }, [])
  const view = useMemo(() => (preview ? makeView(preview, { lens: 'hotspots', window: 'all', bots: false, file: null }) : null), [preview])

  function submit(e: React.FormEvent) {
    e.preventDefault()
    const repo = parseRepo(input)
    if (!repo) {
      setError('Enter a public GitHub repository, like expressjs/express or its full URL.')
      return
    }
    window.location.search = `?repo=${repo}`
  }

  return (
    <div className="landing">
      <header className="rail rail-landing">
        <div className="rail-brand">
          <Mark />
          <span className="rail-name">Strata</span>
        </div>
        <nav className="landing-nav">
          <a href="#run-locally">Run locally</a>
          <a href="#method">How it works</a>
          <a href={SOURCE} className="landing-source">
            <GitBranch size={16} strokeWidth={1.75} aria-hidden="true" />
            Source
          </a>
        </nav>
      </header>

      <main>
        <section className="hero">
          <div className="hero-copy">
            <h1>Find the code your team keeps rewriting</h1>
            <p className="hero-lede">
              Strata reads a repository's git history and maps three risks: hotspots that are complex and constantly changing, files that always change together, and files only one quiet author understands.
            </p>
            <form className="repo-form" onSubmit={submit} noValidate>
              <label htmlFor="repo" className="sr-only">
                GitHub repository
              </label>
              <input
                id="repo"
                value={input}
                onChange={(e) => {
                  setInput(e.target.value)
                  setError('')
                }}
                placeholder="owner/name or a GitHub URL"
                autoComplete="off"
                spellCheck={false}
                aria-invalid={error !== ''}
                aria-describedby={error ? 'repo-error' : 'repo-hint'}
              />
              <button className="button button-primary button-lg" type="submit">
                Analyse repository
              </button>
            </form>
            {error ? (
              <p id="repo-error" className="error">
                {error}
              </p>
            ) : (
              <p id="repo-hint" className="panel-hint">
                Public repositories up to 250 MB. A first analysis takes 10 to 60 seconds; results are cached per commit.
              </p>
            )}

            <h2 className="featured-title">Already charted</h2>
            <ul className="featured">
              {FEATURED.map((f) => (
                <li key={f.repo}>
                  <a href={`?repo=${f.repo}`}>
                    <code>{f.repo}</code>
                    <span>{f.note}</span>
                    <ArrowRight size={16} strokeWidth={1.75} aria-hidden="true" />
                  </a>
                </li>
              ))}
            </ul>
          </div>

          <figure className="hero-map" aria-label="Hotspot map of expressjs/express">
            {view ? (
              <>
                <MapView view={view} lens="hotspots" selected={null} onSelect={() => (window.location.search = '?repo=expressjs/express')} />
                <figcaption>
                  <span>expressjs/express, all history</span>
                  <Legend lens="hotspots" maxRevisions={view.maxRevisions} compact />
                </figcaption>
              </>
            ) : (
              <div className="hero-map-placeholder" />
            )}
          </figure>
        </section>

        <section className="method" id="method">
          <h2>How the numbers work</h2>
          <div className="method-grid">
            <div>
              <h3>Hotspots</h3>
              <p>
                A file's change count in the window, multiplied by its indentation complexity, a language-neutral stand-in for nesting. Both are normalised, so the top file scores 1. Big files nobody touches and busy files that are trivial both
                fall away.
              </p>
            </div>
            <div>
              <h3>Change coupling</h3>
              <p>Shared commits divided by the average change count of the two files. A pair needs at least three shared commits and 30%. Commits touching more than 30 files are ignored, since they are usually renames or formatting.</p>
            </div>
            <div>
              <h3>Knowledge</h3>
              <p>
                The owner is whoever added the most lines over all history. A file is at risk when its owner wrote 75% or more and has not committed for 90 days. The bus factor is how many top authors could leave before half the files have
                nobody who wrote a real share.
              </p>
            </div>
          </div>
          <p className="method-note">Bot accounts such as dependabot and renovate are left out by default; in many repositories they make most of the commits. Renames are followed, so files keep their history after a move.</p>
        </section>

        <section className="local" id="run-locally">
          <div>
            <h2>Run it on your own code</h2>
            <p>The CLI analyses any local repository, private ones included. Nothing leaves your machine, and source excerpts only appear in your own browser.</p>
          </div>
          <pre className="terminal">
            <code>
              {`git clone https://github.com/abeni-al7/cool-proj
cd cool-proj/projects/strata
make build
./bin/strata ~/code/your-repo`}
            </code>
          </pre>
        </section>
      </main>

      <footer className="landing-foot">
        <span>Strata keeps no accounts and stores only the computed reports. The optional Gemini explanations use your own API key, sent from your browser straight to Google.</span>
      </footer>
    </div>
  )
}
