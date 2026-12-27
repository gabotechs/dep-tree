import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { expect, type Page, test } from '@playwright/test'
import type { Graph } from '../src/types.ts'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const BUILT_INDEX = path.resolve(__dirname, '../../internal/entropy/generated/index.html')
const DATA_PLACEHOLDER = '<script id="__dep_tree_data__" type="application/json">{}</script>'

function sampleGraph(): Graph {
  return {
    enableGui: false,
    nodes: [
      {
        id: 1,
        isEntrypoint: true,
        fileName: 'main.go',
        pathBuf: ['repo', 'main.go'],
        group: 'main',
        dirName: './',
        loc: 14,
        size: 2,
      },
      {
        id: 2,
        isEntrypoint: false,
        fileName: 'root.go',
        pathBuf: ['repo', 'cmd', 'root.go'],
        group: 'cmd',
        dirName: 'cmd/',
        loc: 120,
        size: 8,
      },
      {
        id: 3,
        isEntrypoint: false,
        fileName: 'util.go',
        pathBuf: ['repo', 'internal', 'util.go'],
        group: 'internal',
        dirName: 'internal/',
        loc: 40,
        size: 4,
      },
    ],
    links: [
      { from: 1, to: 2, isCyclic: false },
      { from: 2, to: 3, isCyclic: false },
    ],
  }
}

async function openRenderedGraph(page: Page, graph: Graph): Promise<() => void> {
  const html = fs.readFileSync(BUILT_INDEX, 'utf8')
  expect(html).toContain(DATA_PLACEHOLDER)

  const injected = html.replace(
    DATA_PLACEHOLDER,
    `<script id="__dep_tree_data__" type="application/json">${JSON.stringify(graph)}</script>`,
  )
  const tmpFile = path.join(
    os.tmpdir(),
    `dep-tree-e2e-${Date.now()}-${Math.random().toString(36).slice(2)}.html`,
  )
  fs.writeFileSync(tmpFile, injected, 'utf8')

  await page.goto(pathToFileURL(tmpFile).href)
  await expect(page.locator('canvas')).toBeVisible()

  return () => fs.rmSync(tmpFile, { force: true })
}

async function get3DLabelTexts(page: Page): Promise<string[]> {
  const texts = await page.locator('.nodeLabelSelected').allTextContents()
  return texts.map((t) => t.trim()).sort()
}

/**
 * Measures peak pixel brightness (0-255) of the real rendered WebGL sphere above the
 * selected node's 3D label pill using Playwright's compositor screenshot.
 */
async function measureSelectedSphereBrightness(page: Page): Promise<number | null> {
  const box = await page.locator('.nodeLabelSelectedPrimary').boundingBox()
  const viewport = page.viewportSize()
  if (!box || !viewport) return null

  // The label sits `top: 22px` below the projected sphere center (~11px above its top edge).
  // Use a 16x16 clip so we sample the sphere itself without overlapping the pill border.
  const size = 16
  const x = box.x + box.width / 2 - size / 2
  const y = box.y + box.height / 2 - 22 - size / 2
  if (x < 0 || y < 0 || x + size > viewport.width || y + size > viewport.height) {
    return null
  }
  const png = await page.screenshot({
    clip: { x, y, width: size, height: size },
  })
  const b64 = png.toString('base64')

  return page.evaluate(async (base64) => {
    const img = new Image()
    img.src = `data:image/png;base64,${base64}`
    await img.decode()
    const canvas = document.createElement('canvas')
    canvas.width = img.width
    canvas.height = img.height
    const ctx = canvas.getContext('2d')
    if (!ctx) return 0
    ctx.drawImage(img, 0, 0)
    const { data } = ctx.getImageData(0, 0, canvas.width, canvas.height)
    let maxChannel = 0
    for (let i = 0; i < data.length; i += 4) {
      const peak = Math.max(data[i], data[i + 1], data[i + 2])
      if (peak > maxChannel) maxChannel = peak
    }
    return maxChannel
  }, b64)
}

test.describe('3D graph interactions (real Chromium + Three.js)', () => {
  test('clears and replaces 3D labels across select, switch, toggle, and deselect with zero console errors', async ({
    page,
  }) => {
    const errors: string[] = []
    page.on('console', (msg) => {
      if (msg.type() === 'error') errors.push(msg.text())
    })
    page.on('pageerror', (err) => errors.push(err.message))

    const cleanup = await openRenderedGraph(page, sampleGraph())
    try {
      // Select main.go -> labels for main.go and its neighbor root.go
      await page.getByRole('button', { name: 'main.go' }).click()
      await expect.poll(() => get3DLabelTexts(page)).toEqual(['main.go', 'root.go'])

      // Switch to root.go via inspector -> labels replace cleanly with zero duplicates
      await page.getByTitle('Jump to cmd/root.go').click()
      await expect.poll(() => get3DLabelTexts(page)).toEqual(['cmd/root.go', 'main.go', 'util.go'])

      // Toggle 3D labels off -> all labels disappear immediately
      await page.getByTitle('Toggle 3D selection labels (L)').click()
      await expect(page.locator('.nodeLabelSelected')).toHaveCount(0)

      // Toggle 3D labels back on -> active selection's labels reappear cleanly
      await page.getByTitle('Toggle 3D selection labels (L)').click()
      await expect.poll(() => get3DLabelTexts(page)).toEqual(['cmd/root.go', 'main.go', 'util.go'])

      // Deselect via inspector close button -> all labels clear
      await page.getByTitle('Close inspector (Esc)').click()
      await expect(page.locator('.nodeLabelSelected')).toHaveCount(0)

      expect(errors).toEqual([])
    } finally {
      cleanup()
    }
  })

  test('hiding a folder immediately dims its 3D nodes and showing it restores them', async ({
    page,
  }) => {
    const graph = sampleGraph()
    // Make cmd/root.go a large sphere so its rendered pixels are unambiguous
    graph.nodes[1].size = 10

    const cleanup = await openRenderedGraph(page, graph)
    try {
      // Expand cmd folder and select root.go
      const explorer = page.getByLabel('File explorer')
      await explorer.getByRole('button', { name: 'cmd', exact: true }).click()
      await explorer.getByRole('button', { name: 'root.go', exact: true }).click()
      await expect(page.locator('.nodeLabelSelectedPrimary')).toHaveText('cmd/root.go')
      await expect
        .poll(
          async () => {
            const brightness = await measureSelectedSphereBrightness(page)
            if (brightness !== null && brightness > 150) return brightness
            await page.getByRole('button', { name: 'Focus camera' }).click()
            return brightness
          },
          { intervals: [1000], timeout: 6000 },
        )
        .toBeGreaterThan(150)

      // Hide the cmd folder -> 3D sphere must immediately dim even while selected
      const cmdRow = explorer.getByRole('button', { name: 'cmd', exact: true }).locator('..')
      await cmdRow.getByTitle('Hide folder from graph').click({ force: true })
      await expect(cmdRow.getByTitle('Show folder in graph')).toBeVisible()
      await expect
        .poll(() => measureSelectedSphereBrightness(page), { timeout: 3000 })
        .toBeLessThan(80)

      // Show the cmd folder again -> 3D sphere brightness immediately restores
      await cmdRow.getByTitle('Show folder in graph').click()
      await expect(cmdRow.getByTitle('Hide folder from graph')).toBeAttached()
      await expect
        .poll(() => measureSelectedSphereBrightness(page), { timeout: 3000 })
        .toBeGreaterThan(150)
    } finally {
      cleanup()
    }
  })

  test('clicking a 3D node with slight mouse jitter still focuses it, while a real drag does not click', async ({
    page,
  }) => {
    const graph = sampleGraph()
    graph.nodes[1].size = 10

    const cleanup = await openRenderedGraph(page, graph)
    try {
      // Focus cmd/root.go so it sits centered in the 3D viewport, then capture its screen coords
      const explorer = page.getByLabel('File explorer')
      await explorer.getByRole('button', { name: 'cmd', exact: true }).click()
      await explorer.getByRole('button', { name: 'root.go', exact: true }).click()
      await expect(page.locator('.nodeLabelSelectedPrimary')).toHaveText('cmd/root.go')
      await expect
        .poll(
          async () => {
            const brightness = await measureSelectedSphereBrightness(page)
            if (brightness !== null && brightness > 150) return brightness
            await page.getByRole('button', { name: 'Focus camera' }).click()
            return brightness
          },
          { intervals: [1000], timeout: 6000 },
        )
        .toBeGreaterThan(150)

      const box = await page.locator('.nodeLabelSelectedPrimary').boundingBox()
      if (!box) throw new Error('expected primary 3D label bounding box')
      const cx = box.x + box.width / 2
      const cy = box.y + box.height / 2 - 22

      // Deselect without moving the camera so the sphere stays right at (cx, cy)
      await page.getByTitle('Close inspector (Esc)').click()
      await expect(page.locator('.nodeLabelSelected')).toHaveCount(0)

      // Move onto the sphere, let the 50ms raycaster pick it up, then click with 3.6px jitter
      await page.mouse.move(cx, cy)
      await expect(page.locator('.scene-container .clickable')).toBeAttached()
      await page.mouse.down()
      await page.mouse.move(cx + 3, cy + 2)
      await page.mouse.up()

      await expect(page.locator('.nodeLabelSelectedPrimary')).toHaveText('cmd/root.go')

      // An intentional 30px drag on the sphere must move it without triggering a deselect click
      await page.mouse.move(cx, cy)
      await page.mouse.down()
      await page.mouse.move(cx + 30, cy + 10, { steps: 5 })
      await expect
        .poll(async () => {
          const dragged = await page.locator('.nodeLabelSelectedPrimary').boundingBox()
          return dragged ? Math.hypot(dragged.x - box.x, dragged.y - box.y) : 0
        })
        .toBeGreaterThan(10)
      await page.mouse.up()

      await expect(page.locator('.nodeLabelSelectedPrimary')).toHaveText('cmd/root.go')
    } finally {
      cleanup()
    }
  })
})
