const nf = new Intl.NumberFormat('en-US')
const df = new Intl.DateTimeFormat('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
const mf = new Intl.DateTimeFormat('en-US', { year: 'numeric', month: 'short' })

export const num = (n: number) => nf.format(n)
export const date = (unix: number) => df.format(new Date(unix * 1000))
export const month = (unix: number) => mf.format(new Date(unix * 1000))
export const pct = (f: number) => `${Math.round(f * 100)}%`

/** "3 days", "5 months", "2 years" between two unix times. */
export function span(fromUnix: number, toUnix: number): string {
  const days = Math.max(0, Math.round((toUnix - fromUnix) / 86400))
  if (days < 1) return 'today'
  if (days < 45) return plural(days, 'day')
  if (days < 548) return plural(Math.round(days / 30.4), 'month')
  return plural(Math.round(days / 365), 'year')
}

export const plural = (n: number, word: string) => `${num(n)} ${word}${n === 1 ? '' : 's'}`

export function basename(path: string) {
  const i = path.lastIndexOf('/')
  return i < 0 ? path : path.slice(i + 1)
}

export function dirname(path: string) {
  const i = path.lastIndexOf('/')
  return i < 0 ? '' : path.slice(0, i)
}
