export interface GraphSettings {
  // Display & Visuals
  highlightCycles: boolean
  showLabels: boolean
  bloomStrength: number
  bloomRadius: number
  bloomThreshold: number
  nodeResolution: number
  linkWidth: number
  linkHighlightWidth: number
  nodeAlpha: number
  unselectedNodeAlpha: number
  ignoredNodeAlpha: number
  linkAlpha: number
  unselectedLinkAlpha: number
  ignoredLinkAlpha: number

  // Physics & Layout
  linkDistance: number
  fileNodeRepulsion: number
  dirNodeRepulsion: number
  packageNodeRepulsion: number
  fileLinkStrength: number
  dirLinkStrength: number
  packageLinkStrength: number

  // Camera
  defaultDistance: number
}

export const DOUBLE_CLICK_INTERVAL_MS = 350

export const DEFAULT_SETTINGS: GraphSettings = {
  highlightCycles: false,
  showLabels: true,
  bloomStrength: 0.85,
  bloomRadius: 0.45,
  bloomThreshold: 0.12,
  nodeResolution: 16,
  linkWidth: 0.5,
  linkHighlightWidth: 2,
  nodeAlpha: 1,
  unselectedNodeAlpha: 0.1,
  ignoredNodeAlpha: 0.05,
  linkAlpha: 0.3,
  unselectedLinkAlpha: 0.08,
  ignoredLinkAlpha: 0.02,

  linkDistance: 30,
  fileNodeRepulsion: 30,
  dirNodeRepulsion: 50,
  packageNodeRepulsion: 50,
  fileLinkStrength: 1,
  dirLinkStrength: 1,
  packageLinkStrength: 1,

  defaultDistance: 400,
}

export type NumericSettingKey = {
  [K in keyof GraphSettings]: GraphSettings[K] extends number ? K : never
}[keyof GraphSettings]

export interface SliderSettingConfig {
  key: NumericSettingKey
  label: string
  min: number
  max: number
  step: number
  format?: (value: number) => string
}

const fmt2 = (v: number) => v.toFixed(2)
const fmt1 = (v: number) => v.toFixed(1)
const fmtPct = (v: number) => `${Math.round(v * 100)}%`

export const SLIDER_SECTIONS: Record<'visuals' | 'opacity' | 'physics', SliderSettingConfig[]> = {
  visuals: [
    { key: 'bloomStrength', label: 'Bloom intensity', min: 0, max: 3, step: 0.05, format: fmt2 },
    { key: 'bloomRadius', label: 'Bloom radius', min: 0, max: 1.5, step: 0.05, format: fmt2 },
    { key: 'bloomThreshold', label: 'Bloom threshold', min: 0, max: 1, step: 0.02, format: fmt2 },
    { key: 'nodeResolution', label: 'Sphere detail', min: 6, max: 32, step: 2 },
    { key: 'linkWidth', label: 'Edge width', min: 0.1, max: 3, step: 0.1, format: fmt1 },
    {
      key: 'linkHighlightWidth',
      label: 'Highlighted edge width',
      min: 0.5,
      max: 6,
      step: 0.25,
      format: fmt2,
    },
    { key: 'defaultDistance', label: 'Focus distance', min: 100, max: 900, step: 20 },
  ],
  opacity: [
    { key: 'nodeAlpha', label: 'Node opacity', min: 0.1, max: 1, step: 0.05, format: fmtPct },
    {
      key: 'unselectedNodeAlpha',
      label: 'Dimmed node opacity',
      min: 0.02,
      max: 0.6,
      step: 0.02,
      format: fmtPct,
    },
    {
      key: 'ignoredNodeAlpha',
      label: 'Hidden node opacity',
      min: 0,
      max: 0.3,
      step: 0.01,
      format: fmtPct,
    },
    { key: 'linkAlpha', label: 'Edge opacity', min: 0.05, max: 1, step: 0.05, format: fmtPct },
    {
      key: 'unselectedLinkAlpha',
      label: 'Dimmed edge opacity',
      min: 0,
      max: 0.5,
      step: 0.02,
      format: fmtPct,
    },
    {
      key: 'ignoredLinkAlpha',
      label: 'Hidden edge opacity',
      min: 0,
      max: 0.2,
      step: 0.01,
      format: fmtPct,
    },
  ],
  physics: [
    { key: 'linkDistance', label: 'Link distance', min: 5, max: 150, step: 1 },
    { key: 'fileNodeRepulsion', label: 'File repulsion', min: 0, max: 200, step: 2 },
    { key: 'dirNodeRepulsion', label: 'Folder repulsion', min: 0, max: 200, step: 2 },
    { key: 'packageNodeRepulsion', label: 'Package repulsion', min: 0, max: 200, step: 2 },
    {
      key: 'fileLinkStrength',
      label: 'File link strength',
      min: 0,
      max: 4,
      step: 0.1,
      format: fmt1,
    },
    {
      key: 'dirLinkStrength',
      label: 'Folder link strength',
      min: 0,
      max: 4,
      step: 0.1,
      format: fmt1,
    },
    {
      key: 'packageLinkStrength',
      label: 'Package link strength',
      min: 0,
      max: 4,
      step: 0.1,
      format: fmt1,
    },
  ],
}

export function countModifiedSettings(settings: GraphSettings): number {
  let count = 0
  for (const key of Object.keys(DEFAULT_SETTINGS) as (keyof GraphSettings)[]) {
    if (settings[key] !== DEFAULT_SETTINGS[key]) {
      count++
    }
  }
  return count
}
