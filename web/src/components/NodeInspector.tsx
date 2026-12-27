import { useState } from 'react'
import { getNodeDisplayPath, getNodeRgba, type NodeRelations } from '../graphHelpers.ts'
import type { XNode } from '../XGraph.ts'
import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  CycleIcon,
  FileTypeBadge,
  FocusTargetIcon,
  XIcon,
} from './Icons.tsx'

export interface NodeInspectorProps {
  node: XNode
  relations: NodeRelations
  onClose: () => void
  onFocusNode: (node: XNode) => void
  onSelectNode: (node: XNode) => void
}

type InspectorTab = 'imports' | 'importedBy'

export function NodeInspector({
  node,
  relations,
  onClose,
  onFocusNode,
  onSelectNode,
}: NodeInspectorProps) {
  const [preferredTab, setPreferredTab] = useState<InspectorTab>('imports')

  const activeTab: InspectorTab =
    preferredTab === 'imports' && relations.imports.length === 0 && relations.importedBy.length > 0
      ? 'importedBy'
      : preferredTab === 'importedBy' &&
          relations.importedBy.length === 0 &&
          relations.imports.length > 0
        ? 'imports'
        : preferredTab

  const accentColor = getNodeRgba(node, 1)
  const items = activeTab === 'imports' ? relations.imports : relations.importedBy

  return (
    <aside
      aria-label="File inspector"
      className="fixed top-16 right-3 bottom-3 z-20 w-80 max-w-[calc(100vw-1.5rem)] flex flex-col rounded-2xl hud-glass overflow-hidden select-none"
    >
      {/* Header */}
      <div className="px-4 pt-3.5 pb-3 border-b border-white/[0.08]">
        <div className="flex items-start justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <span
              className="w-2.5 h-2.5 rounded-full shrink-0"
              style={{
                backgroundColor: accentColor,
                boxShadow: `0 0 10px ${accentColor}`,
              }}
              aria-hidden="true"
            />
            <h2
              className="text-sm font-semibold text-slate-100 truncate font-mono"
              title={node.fileName}
            >
              {node.fileName}
            </h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            title="Close inspector (Esc)"
            className="p-1 -mr-1 -mt-0.5 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.08] transition-colors shrink-0"
          >
            <XIcon className="w-4 h-4" />
          </button>
        </div>

        <p
          className="mt-1 text-[11px] font-mono text-slate-400 truncate"
          title={getNodeDisplayPath(node)}
        >
          {node.dirName}
        </p>

        {/* Badges */}
        <div className="mt-2.5 flex flex-wrap items-center gap-1.5">
          {node.isEntrypoint && (
            <span className="px-2 py-0.5 rounded-md bg-cyan-500/20 text-cyan-300 border border-cyan-400/30 text-[10px] font-medium uppercase tracking-wider">
              Entrypoint
            </span>
          )}
          {node.group && (
            <span className="px-2 py-0.5 rounded-md bg-white/[0.06] text-slate-300 border border-white/[0.08] text-[10px] font-mono">
              pkg: {node.group}
            </span>
          )}
          {relations.cyclicCount > 0 && (
            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-rose-500/15 text-rose-300 border border-rose-400/30 text-[10px] font-medium">
              <CycleIcon className="w-2.5 h-2.5" />
              {relations.cyclicCount} {relations.cyclicCount === 1 ? 'cycle' : 'cycles'}
            </span>
          )}
          {node.ignore && (
            <span className="px-2 py-0.5 rounded-md bg-slate-500/20 text-slate-300 border border-slate-400/25 text-[10px] font-medium">
              Hidden
            </span>
          )}
        </div>
      </div>

      {/* Metrics grid */}
      <div className="grid grid-cols-3 divide-x divide-white/[0.07] border-b border-white/[0.08] bg-white/[0.02]">
        <div className="px-3 py-2.5 text-center">
          <div className="text-sm font-mono font-semibold text-slate-100">
            {node.loc.toLocaleString()}
          </div>
          <div className="text-[10px] uppercase tracking-wider text-slate-500 mt-0.5">LOC</div>
        </div>
        <div className="px-3 py-2.5 text-center">
          <div className="text-sm font-mono font-semibold text-emerald-300">
            {relations.imports.length}
          </div>
          <div className="text-[10px] uppercase tracking-wider text-slate-500 mt-0.5">Imports</div>
        </div>
        <div className="px-3 py-2.5 text-center">
          <div className="text-sm font-mono font-semibold text-amber-300">
            {relations.importedBy.length}
          </div>
          <div className="text-[10px] uppercase tracking-wider text-slate-500 mt-0.5">
            Dependents
          </div>
        </div>
      </div>

      {/* Quick action */}
      <div className="px-3.5 py-2.5 border-b border-white/[0.08]">
        <button
          type="button"
          onClick={() => onFocusNode(node)}
          className="w-full flex items-center justify-center gap-1.5 h-8 rounded-lg bg-cyan-500/15 hover:bg-cyan-500/25 text-cyan-300 border border-cyan-400/25 text-xs font-medium transition-colors"
        >
          <FocusTargetIcon className="w-3.5 h-3.5" />
          <span>Focus camera</span>
        </button>
      </div>

      {/* Tabs */}
      <div className="flex p-1.5 gap-1 border-b border-white/[0.08] bg-black/20">
        <button
          type="button"
          onClick={() => setPreferredTab('imports')}
          className={`flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-medium transition-colors ${
            activeTab === 'imports'
              ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-inset ring-emerald-400/30'
              : 'text-slate-400 hover:text-slate-200 hover:bg-white/[0.04]'
          }`}
        >
          <ArrowUpRightIcon className="w-3.5 h-3.5" />
          <span>Imports</span>
          <span className="font-mono text-[10px] opacity-80">({relations.imports.length})</span>
        </button>
        <button
          type="button"
          onClick={() => setPreferredTab('importedBy')}
          className={`flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-medium transition-colors ${
            activeTab === 'importedBy'
              ? 'bg-amber-500/15 text-amber-300 ring-1 ring-inset ring-amber-400/30'
              : 'text-slate-400 hover:text-slate-200 hover:bg-white/[0.04]'
          }`}
        >
          <ArrowDownLeftIcon className="w-3.5 h-3.5" />
          <span>Imported by</span>
          <span className="font-mono text-[10px] opacity-80">({relations.importedBy.length})</span>
        </button>
      </div>

      {/* Dependency list */}
      <div className="flex-1 overflow-y-auto scrollbar-transparent p-2 space-y-0.5">
        {items.length === 0 ? (
          <div className="flex flex-col items-center justify-center h-32 text-center px-4">
            <p className="text-xs text-slate-500">
              {activeTab === 'imports'
                ? 'This file has no local imports.'
                : 'No local files import this file.'}
            </p>
          </div>
        ) : (
          items.map((item) => {
            const itemColor = getNodeRgba(item.node, 1)
            return (
              <button
                key={item.node.id}
                type="button"
                onClick={() => onSelectNode(item.node)}
                className="w-full text-left flex items-center gap-2.5 px-2.5 py-2 rounded-lg hover:bg-white/[0.07] transition-colors group"
                title={`Jump to ${getNodeDisplayPath(item.node)}`}
              >
                <FileTypeBadge fileName={item.node.fileName} color={itemColor} />
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-1.5">
                    <span className="text-xs font-mono text-slate-200 group-hover:text-white truncate">
                      {item.node.fileName}
                    </span>
                    {item.isCyclic && (
                      <span className="px-1.5 py-0.5 rounded bg-rose-500/20 text-rose-300 text-[9px] font-medium uppercase tracking-wide shrink-0">
                        cycle
                      </span>
                    )}
                    {!item.isCyclic && item.isMutual && (
                      <span className="px-1.5 py-0.5 rounded bg-orange-500/20 text-orange-300 text-[9px] font-medium uppercase tracking-wide shrink-0">
                        mutual
                      </span>
                    )}
                  </div>
                  <div className="text-[10px] font-mono text-slate-500 truncate">
                    {item.node.dirName}
                  </div>
                </div>
                <span className="text-[10px] font-mono text-slate-600 group-hover:text-slate-400 shrink-0">
                  {item.node.loc}
                </span>
              </button>
            )
          })
        )}
      </div>
    </aside>
  )
}
