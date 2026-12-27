import { useState } from 'react'
import {
  DEFAULT_SETTINGS,
  type GraphSettings,
  type NumericSettingKey,
  SLIDER_SECTIONS,
  type SliderSettingConfig,
} from '../settings.ts'
import { RotateCcwIcon, SparklesIcon, XIcon } from './Icons.tsx'

export interface SettingsDrawerProps {
  settings: GraphSettings
  modifiedCount: number
  onChange: <K extends keyof GraphSettings>(key: K, value: GraphSettings[K]) => void
  onReset: () => void
  onReheat: () => void
  onClose: () => void
}

type SettingsTab = 'display' | 'physics'

export function SettingsDrawer({
  settings,
  modifiedCount,
  onChange,
  onReset,
  onReheat,
  onClose,
}: SettingsDrawerProps) {
  const [tab, setTab] = useState<SettingsTab>('display')

  return (
    <aside
      aria-label="Display and physics settings"
      className="fixed top-16 right-3 bottom-3 z-20 w-80 max-w-[calc(100vw-1.5rem)] flex flex-col rounded-2xl hud-glass overflow-hidden select-none"
    >
      {/* Header */}
      <div className="flex items-center justify-between px-4 py-3 border-b border-white/[0.08]">
        <div className="flex items-center gap-2">
          <h2 className="text-sm font-semibold text-slate-100 tracking-tight">Settings</h2>
          {modifiedCount > 0 && (
            <span className="px-1.5 py-0.5 rounded-md bg-cyan-500/20 text-cyan-300 font-mono text-[10px]">
              {modifiedCount} modified
            </span>
          )}
        </div>
        <button
          type="button"
          onClick={onClose}
          title="Close settings (Esc)"
          className="p-1 -mr-1 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.08] transition-colors"
        >
          <XIcon className="w-4 h-4" />
        </button>
      </div>

      {/* Section tabs */}
      <div className="flex p-1.5 gap-1 border-b border-white/[0.08] bg-black/20">
        <button
          type="button"
          onClick={() => setTab('display')}
          className={`flex-1 py-1.5 rounded-lg text-xs font-medium transition-colors ${
            tab === 'display'
              ? 'bg-cyan-500/15 text-cyan-300 ring-1 ring-inset ring-cyan-400/30'
              : 'text-slate-400 hover:text-slate-200 hover:bg-white/[0.04]'
          }`}
        >
          Display
        </button>
        <button
          type="button"
          onClick={() => setTab('physics')}
          className={`flex-1 py-1.5 rounded-lg text-xs font-medium transition-colors ${
            tab === 'physics'
              ? 'bg-cyan-500/15 text-cyan-300 ring-1 ring-inset ring-cyan-400/30'
              : 'text-slate-400 hover:text-slate-200 hover:bg-white/[0.04]'
          }`}
        >
          Physics
        </button>
      </div>

      {/* Scrollable controls */}
      <div className="flex-1 overflow-y-auto scrollbar-transparent px-4 py-3 space-y-5">
        {tab === 'display' ? (
          <>
            <div className="space-y-2.5">
              <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                Overlays
              </div>
              <ToggleRow
                label="Highlight circular dependencies"
                checked={settings.highlightCycles}
                onChange={(v) => onChange('highlightCycles', v)}
              />
              <ToggleRow
                label="Show 3D selection labels"
                checked={settings.showLabels}
                onChange={(v) => onChange('showLabels', v)}
              />
            </div>

            <SliderGroup
              title="Bloom & Geometry"
              configs={SLIDER_SECTIONS.visuals}
              settings={settings}
              onChange={onChange}
            />

            <SliderGroup
              title="Opacity"
              configs={SLIDER_SECTIONS.opacity}
              settings={settings}
              onChange={onChange}
            />
          </>
        ) : (
          <SliderGroup
            title="Force Simulation"
            configs={SLIDER_SECTIONS.physics}
            settings={settings}
            onChange={onChange}
          />
        )}
      </div>

      {/* Footer actions */}
      <div className="flex items-center gap-2 px-3.5 py-3 border-t border-white/[0.08] bg-black/20">
        <button
          type="button"
          onClick={onReheat}
          className="flex-1 flex items-center justify-center gap-1.5 h-8 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] text-slate-200 border border-white/[0.09] text-xs font-medium transition-colors"
        >
          <SparklesIcon className="w-3.5 h-3.5 text-cyan-400" />
          <span>Reheat</span>
        </button>
        <button
          type="button"
          onClick={onReset}
          disabled={modifiedCount === 0}
          className="flex-1 flex items-center justify-center gap-1.5 h-8 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] disabled:opacity-35 disabled:pointer-events-none text-slate-200 border border-white/[0.09] text-xs font-medium transition-colors"
        >
          <RotateCcwIcon className="w-3.5 h-3.5" />
          <span>Reset</span>
        </button>
      </div>
    </aside>
  )
}

function ToggleRow({
  label,
  checked,
  onChange,
}: {
  label: string
  checked: boolean
  onChange: (value: boolean) => void
}) {
  return (
    <label className="flex items-center justify-between gap-3 cursor-pointer group">
      <span className="text-xs text-slate-300 group-hover:text-slate-100 transition-colors">
        {label}
      </span>
      <button
        type="button"
        role="switch"
        aria-checked={checked}
        onClick={() => onChange(!checked)}
        className={`relative inline-flex h-5 w-9 shrink-0 rounded-full transition-colors ${
          checked ? 'bg-cyan-500/80' : 'bg-white/10'
        }`}
      >
        <span
          className={`pointer-events-none inline-block h-4 w-4 rounded-full bg-white shadow transform transition-transform mt-0.5 ${
            checked ? 'translate-x-[18px]' : 'translate-x-0.5'
          }`}
        />
      </button>
    </label>
  )
}

function SliderGroup({
  title,
  configs,
  settings,
  onChange,
}: {
  title: string
  configs: SliderSettingConfig[]
  settings: GraphSettings
  onChange: <K extends NumericSettingKey>(key: K, value: number) => void
}) {
  return (
    <div className="space-y-3">
      <div className="text-[10px] font-semibold uppercase tracking-wider text-slate-500">
        {title}
      </div>
      {configs.map((cfg) => {
        const value = settings[cfg.key]
        const isModified = value !== DEFAULT_SETTINGS[cfg.key]
        const display = cfg.format ? cfg.format(value) : String(value)

        return (
          <div key={cfg.key} className="space-y-1.5">
            <div className="flex items-center justify-between text-xs">
              <span className={isModified ? 'text-cyan-200' : 'text-slate-300'}>{cfg.label}</span>
              <span className="font-mono text-[11px] text-slate-400">{display}</span>
            </div>
            <input
              type="range"
              min={cfg.min}
              max={cfg.max}
              step={cfg.step}
              value={value}
              onChange={(e) => onChange(cfg.key, Number(e.target.value))}
              className="hud-slider w-full"
            />
          </div>
        )
      })}
    </div>
  )
}
