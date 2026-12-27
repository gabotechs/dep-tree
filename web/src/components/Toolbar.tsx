import { useCallback, useRef, useState } from 'react'
import { useDismiss } from '../@utils/useDismiss.ts'
import { formatCompactNumber, type GraphStats } from '../graphHelpers.ts'
import { CycleIcon, HelpCircleIcon, MaximizeIcon, SlidersIcon, TagIcon, XIcon } from './Icons.tsx'

export interface ToolbarProps {
  stats: GraphStats
  highlightCycles: boolean
  showLabels: boolean
  isSettingsOpen: boolean
  modifiedSettingsCount: number
  onToggleCycles: () => void
  onToggleLabels: () => void
  onZoomToFit: () => void
  onToggleSettings: () => void
}

const SHORTCUTS: { keys: string[]; label: string }[] = [
  { keys: ['/', '⌘K'], label: 'Search files' },
  { keys: ['B'], label: 'Toggle explorer' },
  { keys: ['F'], label: 'Fit graph to view' },
  { keys: ['C'], label: 'Highlight cycles' },
  { keys: ['L'], label: 'Toggle 3D labels' },
  { keys: ['S'], label: 'Display & physics settings' },
  { keys: ['Esc'], label: 'Clear selection / close' },
]

export function Toolbar({
  stats,
  highlightCycles,
  showLabels,
  isSettingsOpen,
  modifiedSettingsCount,
  onToggleCycles,
  onToggleLabels,
  onZoomToFit,
  onToggleSettings,
}: ToolbarProps) {
  const [showHelp, setShowHelp] = useState(false)
  const helpRef = useRef<HTMLDivElement>(null)
  const closeHelp = useCallback(() => setShowHelp(false), [])

  useDismiss(helpRef, closeHelp, showHelp)

  return (
    <div className="fixed top-3 right-3 z-30 flex items-center gap-2 select-none">
      {/* Compact stats pill */}
      <div className="hidden md:flex items-center gap-3 px-3.5 h-10 rounded-xl hud-glass text-xs text-slate-400">
        <span className="flex items-center gap-1.5">
          <span className="font-mono font-medium text-slate-200">
            {formatCompactNumber(stats.fileCount)}
          </span>
          <span>files</span>
        </span>
        <span className="w-px h-3.5 bg-white/10" aria-hidden="true" />
        <span className="flex items-center gap-1.5">
          <span className="font-mono font-medium text-slate-200">
            {formatCompactNumber(stats.linkCount)}
          </span>
          <span>edges</span>
        </span>
        <span className="w-px h-3.5 bg-white/10" aria-hidden="true" />
        <span className="flex items-center gap-1.5">
          <span className="font-mono font-medium text-slate-200">
            {formatCompactNumber(stats.totalLoc)}
          </span>
          <span>LOC</span>
        </span>
      </div>

      {/* Action buttons pill */}
      <div className="flex items-center gap-1 p-1 h-10 rounded-xl hud-glass">
        <button
          type="button"
          onClick={onToggleCycles}
          title="Highlight circular dependencies (C)"
          aria-pressed={highlightCycles}
          className={`flex items-center gap-1.5 h-8 px-2.5 rounded-lg text-xs font-medium transition-colors ${
            highlightCycles
              ? 'bg-rose-500/20 text-rose-300 ring-1 ring-inset ring-rose-400/40'
              : 'text-slate-300 hover:text-white hover:bg-white/[0.07]'
          }`}
        >
          <CycleIcon className="w-3.5 h-3.5" />
          <span className="hidden sm:inline">Cycles</span>
          {stats.cycleCount > 0 && (
            <span
              className={`px-1.5 py-0.5 rounded-md font-mono text-[10px] leading-none ${
                highlightCycles ? 'bg-rose-500/30 text-rose-200' : 'bg-rose-500/15 text-rose-300/90'
              }`}
            >
              {stats.cycleCount}
            </span>
          )}
        </button>

        <button
          type="button"
          onClick={onToggleLabels}
          title="Toggle 3D selection labels (L)"
          aria-pressed={showLabels}
          className={`flex items-center justify-center w-8 h-8 rounded-lg transition-colors ${
            showLabels
              ? 'bg-cyan-500/15 text-cyan-300 ring-1 ring-inset ring-cyan-400/30'
              : 'text-slate-400 hover:text-white hover:bg-white/[0.07]'
          }`}
        >
          <TagIcon className="w-3.5 h-3.5" />
        </button>

        <button
          type="button"
          onClick={onZoomToFit}
          title="Fit graph to view (F or double-click canvas)"
          className="flex items-center justify-center w-8 h-8 rounded-lg text-slate-300 hover:text-white hover:bg-white/[0.07] transition-colors"
        >
          <MaximizeIcon className="w-3.5 h-3.5" />
        </button>

        <span className="w-px h-4 bg-white/10 mx-0.5" aria-hidden="true" />

        <button
          type="button"
          onClick={onToggleSettings}
          title="Display & physics settings (S)"
          aria-pressed={isSettingsOpen}
          className={`relative flex items-center justify-center w-8 h-8 rounded-lg transition-colors ${
            isSettingsOpen
              ? 'bg-cyan-500/20 text-cyan-300 ring-1 ring-inset ring-cyan-400/40'
              : 'text-slate-300 hover:text-white hover:bg-white/[0.07]'
          }`}
        >
          <SlidersIcon className="w-3.5 h-3.5" />
          {modifiedSettingsCount > 0 && !isSettingsOpen && (
            <span
              className="absolute top-1.5 right-1.5 w-1.5 h-1.5 rounded-full bg-cyan-400"
              aria-hidden="true"
            />
          )}
        </button>

        <div className="relative" ref={helpRef}>
          <button
            type="button"
            onClick={() => setShowHelp((prev) => !prev)}
            title="Controls & keyboard shortcuts"
            aria-expanded={showHelp}
            className={`flex items-center justify-center w-8 h-8 rounded-lg transition-colors ${
              showHelp
                ? 'bg-white/15 text-white'
                : 'text-slate-400 hover:text-white hover:bg-white/[0.07]'
            }`}
          >
            <HelpCircleIcon className="w-3.5 h-3.5" />
          </button>

          {showHelp && (
            <div className="absolute right-0 top-11 w-72 rounded-xl hud-glass-strong p-3.5 text-xs text-slate-300 shadow-2xl">
              <div className="flex items-center justify-between mb-2.5">
                <span className="font-semibold text-slate-100 tracking-tight">
                  Controls & Shortcuts
                </span>
                <button
                  type="button"
                  onClick={() => setShowHelp(false)}
                  className="text-slate-400 hover:text-white p-0.5 rounded"
                  aria-label="Close help"
                >
                  <XIcon className="w-3.5 h-3.5" />
                </button>
              </div>

              <div className="space-y-1.5 mb-3">
                {SHORTCUTS.map((item) => (
                  <div key={item.label} className="flex items-center justify-between">
                    <span className="text-slate-400">{item.label}</span>
                    <div className="flex items-center gap-1">
                      {item.keys.map((k) => (
                        <kbd
                          key={k}
                          className="px-1.5 py-0.5 rounded bg-white/[0.07] border border-white/10 font-mono text-[10px] text-slate-200"
                        >
                          {k}
                        </kbd>
                      ))}
                    </div>
                  </div>
                ))}
              </div>

              <div className="pt-2.5 border-t border-white/[0.08] space-y-1 text-[11px] text-slate-400">
                <p>
                  <span className="text-slate-200 font-medium">Drag</span> canvas to orbit ·{' '}
                  <span className="text-slate-200 font-medium">Scroll</span> to zoom
                </p>
                <p>
                  <span className="text-slate-200 font-medium">Right-drag</span> to pan ·{' '}
                  <span className="text-slate-200 font-medium">Double-click</span> to fit
                </p>
                <p>
                  <span className="text-slate-200 font-medium">Right-click</span> a folder to
                  hide/show it
                </p>
                <p>
                  <span className="text-slate-200 font-medium">Drop a .json</span> file anywhere to
                  load it
                </p>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
