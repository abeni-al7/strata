import { describe, expect, it } from 'vitest'
import { heatLevel, levelThresholds } from './heat'
import { readHash, writeHash } from './model'
import { buildTree } from './tree'
import { chunkText } from './gemini'
import { span } from './format'

describe('heat', () => {
  it('maps zero to level 0 and the maximum to level 5', () => {
    expect(heatLevel(0, 100)).toBe(0)
    expect(heatLevel(100, 100)).toBe(5)
    expect(heatLevel(1, 100)).toBe(1)
  })
  it('gives increasing thresholds', () => {
    const t = levelThresholds(400)
    expect(t).toHaveLength(5)
    for (let i = 1; i < t.length; i++) expect(t[i]!).toBeGreaterThan(t[i - 1]!)
  })
})

describe('hash state', () => {
  it('round-trips settings', () => {
    const s = { lens: 'coupling' as const, window: '90d' as const, bots: true, file: 'lib/a b.js' }
    expect(readHash(writeHash(s))).toEqual(s)
  })
  it('falls back to defaults for unknown values', () => {
    expect(readHash('#lens=evil&window=10y')).toEqual({ lens: 'hotspots', window: '1y', bots: false, file: null })
  })
})

describe('tree', () => {
  it('collapses single-child folder chains', () => {
    const t = buildTree([{ path: 'src/main/java/A.java', loc: 1, complexity: 0 }, { path: 'README', loc: 1, complexity: 0 }], 'r')
    expect(t.children!.map((c) => c.name).sort()).toEqual(['README', 'src/main/java'])
  })
})

describe('gemini stream', () => {
  it('reads text and skips thought parts', () => {
    const chunk = JSON.stringify({ candidates: [{ content: { parts: [{ text: 'plan', thought: true }, { text: 'Hello' }] } }] })
    expect(chunkText(chunk)).toBe('Hello')
    expect(chunkText('not json')).toBe('')
  })
})

describe('format', () => {
  it('describes spans', () => {
    expect(span(0, 3 * 86400)).toBe('3 days')
    expect(span(0, 400 * 86400)).toBe('13 months')
    expect(span(0, 800 * 86400)).toBe('2 years')
  })
})
