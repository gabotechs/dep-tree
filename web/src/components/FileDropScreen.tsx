import { CloudUpload } from 'lucide-react'
import type React from 'react'
import { useRef } from 'react'
import { DepTreeLogo } from './Icons.tsx'

export function DragOverlay() {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#03050c]/85 backdrop-blur-md pointer-events-none">
      <div className="flex flex-col items-center gap-3 px-10 py-8 rounded-2xl border-2 border-dashed border-cyan-400/60 bg-cyan-950/20 shadow-[0_0_60px_rgba(17,142,183,0.25)]">
        <CloudUpload className="w-10 h-10 text-cyan-400" />
        <p className="text-base font-semibold text-slate-100">Drop dep-tree JSON graph</p>
        <p className="text-xs text-slate-400">Release to render the 3D dependency nebula</p>
      </div>
    </div>
  )
}

export function FileDropScreen({
  errorMessage,
  onFilePicked,
}: {
  errorMessage: string | null
  onFilePicked: (file: File | undefined) => void
}) {
  const inputRef = useRef<HTMLInputElement>(null)

  const handleFileSelected = (e: React.ChangeEvent<HTMLInputElement>) => {
    onFilePicked(e.target.files?.[0])
    e.target.value = ''
  }

  return (
    <div className="relative flex flex-col items-center justify-center min-h-screen w-full px-6 text-slate-200 overflow-hidden bg-[#03050c]">
      {/* Subtle ambient glow */}
      <div
        className="pointer-events-none absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[560px] h-[560px] rounded-full opacity-20 blur-3xl"
        style={{
          background: 'radial-gradient(circle, rgba(17,142,183,0.75) 0%, rgba(17,142,183,0) 70%)',
        }}
        aria-hidden="true"
      />

      <div className="relative z-10 w-full max-w-md rounded-2xl hud-glass p-7 text-center">
        <div className="flex items-center justify-center gap-2.5 mb-2">
          <DepTreeLogo className="w-7 h-7 text-[#118eb7]" />
          <h1 className="text-xl font-semibold tracking-tight text-white">dep-tree</h1>
        </div>
        <p className="text-xs text-slate-400 mb-6">3D codebase entropy visualizer</p>

        <button
          type="button"
          onClick={() => inputRef.current?.click()}
          className="w-full group flex flex-col items-center justify-center gap-2.5 px-6 py-8 rounded-xl border border-dashed border-white/15 hover:border-cyan-400/50 bg-white/[0.02] hover:bg-cyan-500/[0.06] transition-all cursor-pointer"
        >
          <div className="w-11 h-11 rounded-xl bg-cyan-500/10 border border-cyan-400/20 flex items-center justify-center text-cyan-400 group-hover:scale-105 transition-transform">
            <CloudUpload className="w-5 h-5" />
          </div>
          <div>
            <p className="text-sm font-medium text-slate-100">Drop a graph JSON file here</p>
            <p className="text-xs text-slate-400 mt-0.5">
              or <span className="text-cyan-400 group-hover:underline">browse from disk</span>
            </p>
          </div>
        </button>

        <input
          ref={inputRef}
          type="file"
          accept=".json,application/json"
          onChange={handleFileSelected}
          className="hidden"
        />

        {errorMessage ? (
          <div className="mt-5 rounded-xl bg-rose-500/10 border border-rose-500/30 px-4 py-3 text-left">
            <div className="text-xs font-semibold text-rose-300">Could not load graph file</div>
            <p className="text-xs text-rose-300/80 font-mono mt-1 break-words">{errorMessage}</p>
          </div>
        ) : (
          <div className="mt-5 rounded-xl bg-amber-500/[0.08] border border-amber-400/20 px-4 py-3 text-left">
            <div className="text-[11px] font-semibold text-amber-300/90">
              Manual JSON loader (experimental)
            </div>
            <p className="text-[11px] text-slate-400 mt-1 leading-relaxed">
              Normally generated automatically via{' '}
              <code className="px-1.5 py-0.5 rounded bg-white/[0.07] text-slate-200 font-mono text-[10px]">
                dep-tree entropy &lt;entrypoint&gt;
              </code>
              . The JSON format reflects an internal structure and may change.
            </p>
          </div>
        )}
      </div>
    </div>
  )
}
