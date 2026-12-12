// Mirrors internal/analysis/report.go. Keep the two in step.

export type WindowName = '90d' | '1y' | 'all'
export type VariantName = 'bots-excluded' | 'bots-included'
export type Trend = 'warming' | 'cooling' | 'steady'
export type OwnerStatus = 'active' | 'quiet' | 'gone'
export type Lens = 'hotspots' | 'coupling' | 'knowledge'

export interface Report {
  meta: Meta
  files: FileInfo[]
  authors: Author[]
  commits: CommitRef[]
  variants: Record<VariantName, Variant>
}

export interface Meta {
  repo: string
  head: string
  headTime: number
  firstTime: number
  commits: number
  botCommits: number
  truncated: boolean
  filesTracked: number
  filesAnalysed: number
  live: boolean
  version: string
}

export interface FileInfo {
  path: string
  loc: number
  complexity: number
}

export interface Author {
  name: string
  commits: number
  lastActive: number
  bot: boolean
}

export interface CommitRef {
  hash: string
  time: number
  author: number
  subject: string
}

export interface Variant {
  windows: Record<WindowName, Window>
  knowledge: Knowledge
  recent: Record<string, number[]>
}

export interface Window {
  from: number
  to: number
  commits: number
  activity: number[]
  bucket: number
  hotspots: Hotspot[]
  coupling: Coupling[]
}

export interface Hotspot {
  file: number
  revisions: number
  added: number
  deleted: number
  authors: number
  lastChanged: number
  score: number
  trend: Trend
}

export interface Coupling {
  a: number
  b: number
  shared: number
  degree: number
}

export interface Knowledge {
  busFactor: number
  busFactorAuthors: number[]
  files: Ownership[]
}

export interface Ownership {
  file: number
  owner: number
  share: number
  knowers: number
  status: OwnerStatus
  atRisk: boolean
  totalAdds: number
}
