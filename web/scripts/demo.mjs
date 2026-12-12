// Records a walkthrough of a running Strata instance.
//
//   node scripts/demo.mjs [url] [out-dir]
//
// Set GEMINI_API_KEY to include the "Explain" step; the key is put in the
// page's sessionStorage, exactly as if the user had pasted it.
import { chromium } from 'playwright'
import { mkdir, readdir, rename } from 'node:fs/promises'
import path from 'node:path'

const url = process.argv[2] ?? 'http://127.0.0.1:7317/'
const out = process.argv[3] ?? 'demo'
const size = { width: 1440, height: 900 }
await mkdir(out, { recursive: true })

const browser = await chromium.launch()
const context = await browser.newContext({ viewport: size, recordVideo: { dir: out, size }, deviceScaleFactor: 1 })
const page = await context.newPage()
const pause = (ms) => page.waitForTimeout(ms)

if (process.env.GEMINI_API_KEY) {
  await page.addInitScript((key) => sessionStorage.setItem('strata.gemini-key', key), process.env.GEMINI_API_KEY)
}

// Move the pointer visibly so the viewer can follow it.
async function clickVisible(locator) {
  const box = await locator.boundingBox()
  if (box) await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 18 })
  await pause(250)
  await locator.click()
}

await page.goto(`${url}#lens=hotspots&window=all`)
await page.getByRole('heading', { name: 'Hotspots' }).waitFor()
await pause(2200)

// Hover a few circles on the map.
const map = page.locator('.map svg')
const mb = await map.boundingBox()
for (const [fx, fy] of [[0.3, 0.42], [0.56, 0.47], [0.62, 0.3]]) {
  await page.mouse.move(mb.x + mb.width * fx, mb.y + mb.height * fy, { steps: 20 })
  await pause(700)
}

// Change the window: rows rerank in place.
await clickVisible(page.getByRole('radio', { name: 'Last year' }))
await pause(1600)
await clickVisible(page.getByRole('radio', { name: 'Last 90 days' }))
await pause(1400)
await clickVisible(page.getByRole('radio', { name: 'All history' }))
await pause(1400)

// Inspect the top hotspot.
await clickVisible(page.locator('.rows .row').first())
await pause(1800)
await page.locator('.side').evaluate((el) => el.scrollTo({ top: 420, behavior: 'smooth' }))
await pause(1600)

if (process.env.GEMINI_API_KEY) {
  await page.locator('.side').evaluate((el) => el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' }))
  await pause(800)
  await clickVisible(page.getByRole('button', { name: 'Explain this file' }))
  await page.locator('.prose').waitFor({ timeout: 60_000 })
  await page.locator('.side').evaluate((el) => el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' }))
  await page.getByRole('button', { name: 'Explain again' }).waitFor({ timeout: 60_000 })
  await page.locator('.side').evaluate((el) => el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' }))
  await pause(5000)
}

// Coupling lens.
await clickVisible(page.getByRole('button', { name: /^All hotspots/ }))
await pause(600)
await clickVisible(page.getByRole('tab', { name: 'Coupling' }))
await pause(2200)
await clickVisible(page.locator('.rows .row').nth(1))
await pause(2200)

// Knowledge lens.
await clickVisible(page.getByRole('tab', { name: 'Knowledge' }))
await page.keyboard.press('Escape')
await pause(3000)

await context.close()
await browser.close()

const [video] = (await readdir(out)).filter((f) => f.endsWith('.webm') && f !== 'strata-demo.webm')
await rename(path.join(out, video), path.join(out, 'strata-demo.webm'))
console.log(`Recorded ${path.join(out, 'strata-demo.webm')}`)
