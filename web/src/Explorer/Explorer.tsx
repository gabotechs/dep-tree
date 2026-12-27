import {
  ChevronDown,
  ChevronRight,
  ChevronsUpDown,
  Eye,
  EyeOff,
  Folder,
  FolderOpen,
  PanelLeft,
  Search,
  X,
} from 'lucide-react'
import type React from 'react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { HSVtoRGB } from '../@utils/HSVtoRGB.ts'
import { useDismiss } from '../@utils/useDismiss.ts'
import { DepTreeLogo, FileTypeBadge } from '../components/Icons.tsx'
import { FileTree } from '../FileTree.ts'
import {
  getNodeDisplayPath,
  getNodeRgba,
  type NodeRelations,
  searchFileNodes,
} from '../graphHelpers.ts'
import type { XNode } from '../XGraph.ts'
import './Explorer.css'

const ID_PREFIX = '__explorer_'

type HighlightKind = 'import' | 'dependent' | 'both'

function collectSubTrees(tree: FileTree<XNode>, out: FileTree<XNode>[] = []): FileTree<XNode>[] {
  out.push(tree)
  for (const child of tree.subTrees.values()) collectSubTrees(child, out)
  return out
}

function getFolderColor(tree: FileTree<XNode>): string {
  const { h, s, v } = tree.__data?.__color ?? { h: 0, s: 0, v: 1 }
  const [r, g, b] = HSVtoRGB(h, s, v)
  return `rgb(${r}, ${g}, ${b})`
}

function isFolderIgnored(folder: FileTree<XNode>, ignoredNodeIds: ReadonlySet<number>): boolean {
  let hasLeaf = false
  for (const leaf of folder.iterLeafs()) {
    hasLeaf = true
    if (!ignoredNodeIds.has(leaf.id)) return false
  }
  return hasLeaf
}

export interface ExplorerProps {
  fileTree: FileTree<XNode>
  fileNodes: XNode[]
  selected?: XNode
  selectedRelations?: NodeRelations
  ignoredNodeIds: ReadonlySet<number>
  isOpen: boolean
  searchInputRef?: React.RefObject<HTMLInputElement | null>
  onToggleOpen: () => void
  onOpenSearch: () => void
  onSelectNode?: (node: XNode) => void
  onToggleNodesIgnored: (nodes: Iterable<XNode>, ignored: boolean) => void
  onResetIgnored: () => void
}

export function Explorer({
  fileTree,
  fileNodes,
  selected,
  selectedRelations,
  ignoredNodeIds,
  isOpen,
  searchInputRef,
  onToggleOpen,
  onOpenSearch,
  onSelectNode,
  onToggleNodesIgnored,
  onResetIgnored,
}: ExplorerProps) {
  const [searchQuery, setSearchQuery] = useState('')
  const [contextMenuProps, setContextMenuProps] = useState<ContextMenuProps>()
  const [expandedFolders, setExpandedFolders] = useState<ReadonlySet<FileTree<XNode>>>(
    () => new Set([fileTree]),
  )

  const allFolders = useMemo(() => collectSubTrees(fileTree), [fileTree])
  const allExpanded = allFolders.every((folder) => expandedFolders.has(folder))

  const rootName = useMemo(() => {
    const stripped = fileTree.name.replace(`${FileTree.ROOT_NAME}/`, '')
    const segments = stripped.split('/').filter(Boolean)
    return segments[segments.length - 1] ?? (stripped || 'root')
  }, [fileTree])

  const selectedAncestors = useMemo(() => {
    const ancestors = new Set<FileTree<XNode>>()
    let curr = selected?.__parent
    while (curr) {
      ancestors.add(curr)
      curr = curr.__parent
    }
    return ancestors
  }, [selected])

  const highlightByNodeId = useMemo(() => {
    const map = new Map<number, HighlightKind>()
    if (!selectedRelations) return map
    for (const item of selectedRelations.imports) {
      map.set(item.node.id, item.isMutual ? 'both' : 'import')
    }
    for (const item of selectedRelations.importedBy) {
      if (!item.isMutual) map.set(item.node.id, 'dependent')
    }
    return map
  }, [selectedRelations])

  useEffect(() => {
    if (!selected) return
    setExpandedFolders((prev) => {
      const next = new Set(prev)
      const addAncestors = (node: XNode) => {
        let curr = node.__parent
        while (curr) {
          next.add(curr)
          curr = curr.__parent
        }
      }
      addAncestors(selected)
      if (selectedRelations) {
        for (const item of selectedRelations.imports) addAncestors(item.node)
        for (const item of selectedRelations.importedBy) addAncestors(item.node)
      }
      return next.size === prev.size ? prev : next
    })
    const timer = setTimeout(
      () =>
        document
          .getElementById(ID_PREFIX + selected.id.toString())
          ?.scrollIntoView({ behavior: 'smooth', block: 'nearest' }),
      60,
    )
    return () => clearTimeout(timer)
  }, [selected, selectedRelations])

  const searchResults = useMemo(
    () => searchFileNodes(fileNodes, searchQuery),
    [fileNodes, searchQuery],
  )

  function handleToggleExpandAll() {
    setExpandedFolders(allExpanded ? new Set([fileTree]) : new Set(allFolders))
  }

  function handleToggleFolderExpand(folder: FileTree<XNode>, expandSubtree = false) {
    setExpandedFolders((prev) => {
      const next = new Set(prev)
      if (next.has(folder)) {
        for (const sub of collectSubTrees(folder)) next.delete(sub)
      } else if (expandSubtree) {
        for (const sub of collectSubTrees(folder)) next.add(sub)
      } else {
        next.add(folder)
      }
      return next
    })
  }

  function handleToggleFolderIgnore(folder: FileTree<XNode>) {
    onToggleNodesIgnored(folder.iterLeafs(), !isFolderIgnored(folder, ignoredNodeIds))
  }

  if (!isOpen) {
    return (
      <div className="fixed top-3 left-3 z-30 flex items-center gap-1 p-1 h-10 rounded-xl hud-glass select-none">
        <button
          type="button"
          onClick={onToggleOpen}
          title="Open file explorer (B)"
          className="flex items-center gap-2 h-8 px-2.5 rounded-lg text-slate-200 hover:text-white hover:bg-white/[0.07] transition-colors"
        >
          <DepTreeLogo className="w-4 h-4 text-[#118eb7]" />
          <span className="text-xs font-semibold tracking-tight">dep-tree</span>
          <PanelLeft className="w-3.5 h-3.5 text-slate-400 ml-0.5" />
        </button>
        <span className="w-px h-4 bg-white/10" aria-hidden="true" />
        <button
          type="button"
          onClick={onOpenSearch}
          title="Search files (/)"
          className="flex items-center justify-center w-8 h-8 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.07] transition-colors"
        >
          <Search className="w-3.5 h-3.5" />
        </button>
      </div>
    )
  }

  return (
    <>
      <aside
        aria-label="File explorer"
        className="fixed top-3 left-3 bottom-3 z-20 w-72 max-w-[calc(100vw-1.5rem)] flex flex-col rounded-2xl hud-glass overflow-hidden select-none"
      >
        {/* Header */}
        <div className="flex items-center justify-between px-3.5 py-2.5 border-b border-white/[0.08]">
          <div className="flex items-center gap-2 min-w-0">
            <DepTreeLogo className="w-4 h-4 text-[#118eb7] shrink-0" />
            <span className="text-sm font-semibold tracking-tight text-slate-100 truncate">
              dep-tree
            </span>
          </div>

          <div className="flex items-center gap-0.5">
            <button
              type="button"
              onClick={handleToggleExpandAll}
              title={allExpanded ? 'Collapse all folders' : 'Expand all folders'}
              className="flex items-center justify-center w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.07] transition-colors"
            >
              <ChevronsUpDown className="w-3.5 h-3.5" />
            </button>
            <button
              type="button"
              onClick={onToggleOpen}
              title="Hide explorer (B)"
              className="flex items-center justify-center w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.07] transition-colors"
            >
              <PanelLeft className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        {/* Search bar */}
        <div className="px-2.5 py-2 border-b border-white/[0.07]">
          <div className="relative flex items-center">
            <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 pointer-events-none" />
            <input
              ref={searchInputRef}
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Escape') {
                  setSearchQuery('')
                  e.currentTarget.blur()
                } else if (e.key === 'Enter' && searchResults.length > 0) {
                  onSelectNode?.(searchResults[0])
                }
              }}
              placeholder="Search files..."
              aria-label="Search files"
              className="w-full h-8 pl-8 pr-8 rounded-lg bg-white/[0.04] hover:bg-white/[0.06] focus:bg-white/[0.07] border border-white/[0.08] focus:border-cyan-400/50 text-xs text-slate-100 placeholder:text-slate-500 outline-none transition-colors"
            />
            {searchQuery ? (
              <button
                type="button"
                onClick={() => setSearchQuery('')}
                aria-label="Clear search"
                className="absolute right-2 p-0.5 rounded text-slate-400 hover:text-white"
              >
                <X className="w-3 h-3" />
              </button>
            ) : (
              <kbd className="absolute right-2 px-1.5 py-0.5 rounded bg-white/[0.06] border border-white/[0.08] font-mono text-[10px] text-slate-500 pointer-events-none">
                /
              </kbd>
            )}
          </div>
        </div>

        {/* Tree or Search Results */}
        <div className="flex-1 overflow-y-auto scrollbar-transparent px-2 py-2">
          {searchQuery.trim() ? (
            searchResults.length === 0 ? (
              <div className="py-10 text-center text-xs text-slate-500">
                No files matching &ldquo;{searchQuery.trim()}&rdquo;
              </div>
            ) : (
              <div className="space-y-0.5">
                <div className="px-2 pb-1 text-[10px] uppercase tracking-wider text-slate-500 font-medium">
                  {searchResults.length} {searchResults.length === 1 ? 'match' : 'matches'}
                </div>
                {searchResults.map((node) => {
                  const isSelected = selected?.id === node.id
                  const color = getNodeRgba(node, 1)
                  return (
                    <button
                      key={node.id}
                      type="button"
                      onClick={() => onSelectNode?.(node)}
                      className={`w-full text-left flex items-center gap-2 px-2 py-1.5 rounded-lg transition-colors ${
                        isSelected
                          ? 'bg-cyan-500/20 text-white ring-1 ring-inset ring-cyan-400/40'
                          : 'hover:bg-white/[0.06] text-slate-200'
                      } ${ignoredNodeIds.has(node.id) ? 'opacity-40' : ''}`}
                      title={getNodeDisplayPath(node)}
                    >
                      <FileTypeBadge fileName={node.fileName} color={color} />
                      <div className="min-w-0 flex-1">
                        <div className="text-xs font-mono truncate">{node.fileName}</div>
                        <div className="text-[10px] font-mono text-slate-500 truncate">
                          {node.dirName}
                        </div>
                      </div>
                      <span className="text-[10px] font-mono text-slate-600 shrink-0">
                        {node.loc}
                      </span>
                    </button>
                  )
                })}
              </div>
            )
          ) : (
            <ExplorerFolder
              folder={fileTree}
              displayName={rootName}
              depth={0}
              expandedFolders={expandedFolders}
              selectedId={selected?.id}
              selectedAncestors={selectedAncestors}
              highlightByNodeId={highlightByNodeId}
              ignoredNodeIds={ignoredNodeIds}
              onToggleExpand={handleToggleFolderExpand}
              onSelectNode={onSelectNode}
              onRightClick={setContextMenuProps}
              onToggleIgnore={handleToggleFolderIgnore}
            />
          )}
        </div>

        {/* Footer: Legend & hidden reset */}
        <div className="px-3 py-2 border-t border-white/[0.08] bg-black/25 text-[10px] text-slate-400">
          {ignoredNodeIds.size > 0 && (
            <div className="flex items-center justify-between mb-1.5 pb-1.5 border-b border-white/[0.07]">
              <span className="text-slate-400">
                <span className="font-mono text-slate-200">{ignoredNodeIds.size}</span> hidden
              </span>
              <button
                type="button"
                onClick={onResetIgnored}
                className="text-cyan-400 hover:text-cyan-300 font-medium transition-colors"
              >
                Show all
              </button>
            </div>
          )}
          <div className="flex items-center justify-between gap-2">
            <span className="inline-flex items-center gap-1">
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400" />
              <span>Imports</span>
            </span>
            <span className="inline-flex items-center gap-1">
              <span className="w-1.5 h-1.5 rounded-full bg-amber-400" />
              <span>Dependents</span>
            </span>
            <span className="inline-flex items-center gap-1">
              <span className="w-1.5 h-1.5 rounded-full bg-rose-400" />
              <span>Mutual</span>
            </span>
          </div>
        </div>
      </aside>

      {contextMenuProps && (
        <ContextMenu
          {...contextMenuProps}
          isExpanded={expandedFolders.has(contextMenuProps.folder)}
          isIgnored={isFolderIgnored(contextMenuProps.folder, ignoredNodeIds)}
          onClose={() => setContextMenuProps(undefined)}
          onToggleIgnore={handleToggleFolderIgnore}
          onToggleSubtree={(folder) => handleToggleFolderExpand(folder, true)}
        />
      )}
    </>
  )
}

interface ContextMenuProps {
  x: number
  y: number
  folder: FileTree<XNode>
  displayName: string
}

function ContextMenu({
  x,
  y,
  folder,
  displayName,
  isExpanded,
  isIgnored,
  onClose,
  onToggleIgnore,
  onToggleSubtree,
}: ContextMenuProps & {
  isExpanded: boolean
  isIgnored: boolean
  onClose: () => void
  onToggleIgnore: (folder: FileTree<XNode>) => void
  onToggleSubtree: (folder: FileTree<XNode>) => void
}) {
  const menuRef = useRef<HTMLDivElement>(null)
  useDismiss(menuRef, onClose)

  return (
    <div
      ref={menuRef}
      role="menu"
      className="fixed z-50 min-w-[164px] p-1 rounded-xl hud-glass-strong text-xs text-slate-200 shadow-2xl"
      style={{ top: y, left: x }}
    >
      <div className="px-2.5 py-1 text-[10px] font-mono text-slate-500 truncate max-w-[200px] border-b border-white/[0.07] mb-1">
        {displayName}/
      </div>
      <button
        type="button"
        role="menuitem"
        onClick={() => {
          onToggleIgnore(folder)
          onClose()
        }}
        className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg hover:bg-white/[0.08] text-left transition-colors"
      >
        {isIgnored ? (
          <>
            <Eye className="w-3.5 h-3.5 text-cyan-400" />
            <span>Show folder</span>
          </>
        ) : (
          <>
            <EyeOff className="w-3.5 h-3.5 text-slate-400" />
            <span>Hide folder</span>
          </>
        )}
      </button>
      <button
        type="button"
        role="menuitem"
        onClick={() => {
          onToggleSubtree(folder)
          onClose()
        }}
        className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg hover:bg-white/[0.08] text-left transition-colors"
      >
        <ChevronsUpDown className="w-3.5 h-3.5 text-slate-400" />
        <span>{isExpanded ? 'Collapse subtree' : 'Expand subtree'}</span>
      </button>
    </div>
  )
}

interface ExplorerFolderProps {
  folder: FileTree<XNode>
  displayName: string
  depth: number
  expandedFolders: ReadonlySet<FileTree<XNode>>
  selectedId?: number
  selectedAncestors: ReadonlySet<FileTree<XNode>>
  highlightByNodeId: ReadonlyMap<number, HighlightKind>
  ignoredNodeIds: ReadonlySet<number>
  onToggleExpand: (folder: FileTree<XNode>) => void
  onSelectNode?: (node: XNode) => void
  onRightClick?: (props: ContextMenuProps) => void
  onToggleIgnore: (folder: FileTree<XNode>) => void
}

function ExplorerFolder({
  folder,
  displayName,
  depth,
  expandedFolders,
  selectedId,
  selectedAncestors,
  highlightByNodeId,
  ignoredNodeIds,
  onToggleExpand,
  onSelectNode,
  onRightClick,
  onToggleIgnore,
}: ExplorerFolderProps) {
  const isExpanded = expandedFolders.has(folder)
  const isIgnored = isFolderIgnored(folder, ignoredNodeIds)
  const hasSelectedDescendant = selectedAncestors.has(folder)
  const color = getFolderColor(folder)

  function handleContextMenu(e: React.MouseEvent<HTMLButtonElement>) {
    e.preventDefault()
    onRightClick?.({
      folder,
      displayName,
      x: e.clientX,
      y: e.clientY,
    })
  }

  return (
    <div className="flex flex-col">
      <div
        style={{ paddingLeft: `${depth * 12 + 6}px` }}
        className={`group flex items-center gap-1 pr-1.5 rounded-lg transition-colors ${
          hasSelectedDescendant
            ? 'bg-white/[0.05] text-slate-100'
            : 'text-slate-300 hover:bg-white/[0.05] hover:text-white'
        } ${isIgnored ? 'opacity-35' : ''}`}
      >
        <button
          type="button"
          onClick={() => onToggleExpand(folder)}
          onContextMenu={handleContextMenu}
          className="flex items-center gap-1.5 flex-1 min-w-0 py-1 text-left cursor-pointer"
        >
          <span className="text-slate-500 shrink-0">
            {isExpanded ? (
              <ChevronDown className="w-3 h-3" />
            ) : (
              <ChevronRight className="w-3 h-3" />
            )}
          </span>
          {isExpanded ? (
            <FolderOpen className="w-3.5 h-3.5 shrink-0" style={{ color }} />
          ) : (
            <Folder className="w-3.5 h-3.5 shrink-0" fill="currentColor" style={{ color }} />
          )}
          <span className="text-xs font-mono truncate flex-1" title={displayName}>
            {displayName}
          </span>
        </button>
        <button
          type="button"
          onClick={() => onToggleIgnore(folder)}
          title={isIgnored ? 'Show folder in graph' : 'Hide folder from graph'}
          className={`p-1 rounded hover:bg-white/10 text-slate-400 hover:text-white transition-opacity shrink-0 ${
            isIgnored ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'
          }`}
        >
          {isIgnored ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
        </button>
      </div>

      {isExpanded && (
        <div className="relative flex flex-col">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute top-0 bottom-1 w-px bg-white/[0.06]"
            style={{ left: `${depth * 12 + 12}px` }}
          />
          {[...folder.subTrees.values()].map((subFolder) => (
            <ExplorerFolder
              key={subFolder.name}
              folder={subFolder}
              displayName={subFolder.name}
              depth={depth + 1}
              expandedFolders={expandedFolders}
              selectedId={selectedId}
              selectedAncestors={selectedAncestors}
              highlightByNodeId={highlightByNodeId}
              ignoredNodeIds={ignoredNodeIds}
              onToggleExpand={onToggleExpand}
              onSelectNode={onSelectNode}
              onRightClick={onRightClick}
              onToggleIgnore={onToggleIgnore}
            />
          ))}
          {[...folder.leafs.values()].map((file) => (
            <FileRow
              key={file.id}
              file={file}
              depth={depth + 1}
              logoColor={color}
              isSelected={selectedId === file.id}
              highlight={highlightByNodeId.get(file.id)}
              isIgnored={ignoredNodeIds.has(file.id)}
              onClick={() => onSelectNode?.(file)}
            />
          ))}
        </div>
      )}
    </div>
  )
}

function FileRow({
  file,
  depth,
  logoColor,
  isSelected,
  highlight,
  isIgnored,
  onClick,
}: {
  file: XNode
  depth: number
  logoColor: string
  isSelected: boolean
  highlight?: HighlightKind
  isIgnored: boolean
  onClick: () => void
}) {
  let rowClass = 'text-slate-300 hover:bg-white/[0.06] hover:text-white'
  let indicator: React.ReactNode = null

  if (highlight === 'import') {
    rowClass = 'bg-emerald-500/[0.13] text-emerald-100 hover:bg-emerald-500/[0.2]'
    indicator = <FlowIndicator dir="out" />
  } else if (highlight === 'dependent') {
    rowClass = 'bg-amber-500/[0.13] text-amber-100 hover:bg-amber-500/[0.2]'
    indicator = <FlowIndicator dir="in" />
  } else if (highlight === 'both') {
    rowClass = 'bg-rose-500/[0.16] text-rose-100 hover:bg-rose-500/[0.24]'
    indicator = <FlowIndicator dir="both" />
  }

  if (isSelected) {
    rowClass = 'bg-cyan-500/20 text-white ring-1 ring-inset ring-cyan-400/45'
    indicator = null
  }

  return (
    <button
      id={`${ID_PREFIX}${file.id}`}
      type="button"
      onClick={onClick}
      style={{ paddingLeft: `${depth * 12 + 12}px` }}
      title={`${getNodeDisplayPath(file)} (${file.loc} LOC)`}
      className={`w-full text-left flex items-center gap-2 pr-2 py-1 rounded-lg transition-colors ${rowClass} ${
        isIgnored ? 'opacity-30 line-through' : ''
      }`}
    >
      <FileTypeBadge fileName={file.fileName} color={logoColor} />
      <span className="text-xs font-mono truncate flex-1">{file.fileName}</span>
      {indicator}
    </button>
  )
}

function FlowIndicator({ dir }: { dir: 'out' | 'in' | 'both' }) {
  return (
    <div className="relative w-7 h-1.5 overflow-hidden shrink-0" aria-hidden="true">
      {dir === 'out' && (
        <div className="absolute top-0 h-1.5 w-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_#34d399] animate-flow-out" />
      )}
      {dir === 'in' && (
        <div className="absolute top-0 h-1.5 w-1.5 rounded-full bg-amber-400 shadow-[0_0_6px_#fbbf24] animate-flow-in" />
      )}
      {dir === 'both' && (
        <>
          <div className="absolute top-0 h-1.5 w-1.5 rounded-full bg-rose-400 shadow-[0_0_6px_#fb7185] animate-flow-out" />
          <div className="absolute top-0 h-1.5 w-1.5 rounded-full bg-rose-300 shadow-[0_0_6px_#fda4af] animate-flow-in" />
        </>
      )}
    </div>
  )
}
