import type { Report } from '../types'

/** Set at build time for the hosted site; empty for the CLI and snapshots. */
export const API = (import.meta.env.VITE_STRATA_API as string | undefined)?.replace(/\/$/, '') ?? ''
export const HOSTED = API !== ''

/** Repositories bundled as static snapshots, so they open instantly. */
export const FEATURED = [
  { repo: 'expressjs/express', note: 'Node web framework, 17 years of history' },
  { repo: 'gin-gonic/gin', note: 'Go HTTP framework' },
  { repo: 'fastapi/fastapi', note: 'Python API framework with translated docs' },
]

const REPO = /^[A-Za-z0-9](?:[A-Za-z0-9]|-[A-Za-z0-9]){0,38}\/[A-Za-z0-9._-]{1,100}$/

/** Mirrors the server's parser; the server still validates on its own. */
export function parseRepo(input: string): string | null {
  let s = input.trim().replace(/\/+$/, '').replace(/\.git$/, '')
  s = s.replace(/^(https?:\/\/)?(www\.)?github\.com\//i, '')
  return REPO.test(s) && !s.endsWith('/.') && !s.endsWith('/..') ? s : null
}

export function repoFromLocation(): string | null {
  const r = new URLSearchParams(window.location.search).get('repo')
  return r ? parseRepo(r) : null
}

export type Progress = { status: 'queued'; position: number } | { status: 'running' }

interface Job {
  repo: string
  head: string
  status: 'queued' | 'running' | 'done' | 'failed'
  error?: string
  position?: number
}

export class HostedError extends Error {}

async function call(path: string, init?: RequestInit): Promise<Response> {
  try {
    return await fetch(`${API}${path}`, init)
  } catch {
    throw new HostedError('The analysis service could not be reached. It may be waking up; try again in a minute.')
  }
}

async function errorOf(res: Response): Promise<HostedError> {
  const body = await res.json().catch(() => null)
  const msg: string = body?.error ?? `The analysis service returned ${res.status}`
  return new HostedError(`${msg.charAt(0).toUpperCase()}${msg.slice(1)}.`)
}

/** Loads a repository's report: a bundled snapshot, or a fresh analysis. */
export async function loadHosted(repo: string, onProgress: (p: Progress) => void, signal: AbortSignal): Promise<Report> {
  if (FEATURED.some((f) => f.repo === repo)) {
    const res = await fetch(`snapshots/${repo.replace('/', '__')}.json`, { signal })
    if (res.ok) return res.json()
  }
  let res = await call('/api/analyses', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ repo }),
    signal,
  })
  if (!res.ok) throw await errorOf(res)
  let job: Job = await res.json()
  while (job.status === 'queued' || job.status === 'running') {
    onProgress(job.status === 'queued' ? { status: 'queued', position: job.position ?? 1 } : { status: 'running' })
    await new Promise((r) => setTimeout(r, 1500))
    signal.throwIfAborted()
    res = await call(`/api/analyses/${job.repo}`, { signal })
    if (!res.ok) throw await errorOf(res)
    job = await res.json()
  }
  if (job.status === 'failed') {
    const msg = job.error ?? 'the analysis failed'
    throw new HostedError(`${msg.charAt(0).toUpperCase()}${msg.slice(1)}.`)
  }
  res = await call(`/api/reports/${job.repo}/${job.head}`, { signal })
  if (!res.ok) throw await errorOf(res)
  return res.json()
}
