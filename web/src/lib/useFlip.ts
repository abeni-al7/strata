import { useLayoutEffect, useRef } from 'react'

/**
 * Animates list rows from their previous position to their new one when the
 * order changes, so a file keeps its identity as it moves up or down the
 * ranking instead of the list being replaced. Rows carry data-key.
 */
export function useFlip(order: string) {
  const ref = useRef<HTMLOListElement>(null)
  const last = useRef(new Map<string, number>())
  useLayoutEffect(() => {
    const list = ref.current
    if (!list) return
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const next = new Map<string, number>()
    for (const el of Array.from(list.children) as HTMLElement[]) {
      const key = el.dataset.key
      if (!key) continue
      const top = el.offsetTop
      next.set(key, top)
      const prev = last.current.get(key)
      if (reduce || prev === undefined || prev === top) continue
      el.animate([{ transform: `translateY(${prev - top}px)` }, { transform: 'translateY(0)' }], {
        duration: 360,
        easing: 'cubic-bezier(0.22, 1, 0.36, 1)',
      })
    }
    last.current = next
  }, [order])
  return ref
}
