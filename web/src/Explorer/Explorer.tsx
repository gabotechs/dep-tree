import type React from 'react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useDismiss } from '../@utils/useDismiss.ts'
import { useForceUpdate } from '../@utils/useForceUpdate.ts'
import {
  ChevronDownIcon,
  ChevronRightIcon,
  ChevronsUpDownIcon,
  DepTreeLogo,
  EyeIcon,
  EyeOffIcon,
  FileTypeBadge,
  FolderIcon,
  FolderOpenIcon,
  PanelLeftIcon,
  SearchIcon,
  XIcon,
} from '../components/Icons.tsx'
import { FileTree } from '../FileTree.ts'
import {
  getNodeDisplayPath,
  getNodeRgba,
  type NodeRelations,
  searchFileNodes,
  setNodesIgnored,
} from '../graphHelpers.ts'
import type { XNode } from '../XGraph.ts'
import { FolderState } from './FolderState.ts'
import './Explorer.css'

const ID_PREFIX = '__explorer_'

enum TAGS {
  SELECTED = 's',
  HIGHLIGHTED = 'h',
  EXPANDED = 'x',
  IGNORE = 'i',
}

enum VALUES {
  IMPORT = 'import',
  DEPENDENT = 'dependent',
  BOTH = 'both',
  YES = 'y',
}

export interface ExplorerProps {
  fileTree: FileTree<XNode>
  fileNodes: XNode[]
  nodesById: Record<number, XNode>
  selected?: XNode
  selectedRelations?: NodeRelations
  ignoredCount: number
  isOpen: boolean
  searchInputRef?: React.RefObject<HTMLInputElement | null>
  onToggleOpen: () => void
  onOpenSearch: () => void
  onSelectNode?: (node: XNode) => void
  onNodesMutated?: () => void
  onResetIgnored?: () => void
}

export function Explorer({
  fileTree,
  fileNodes,
  nodesById,
  selected,
  selectedRelations,
  ignoredCount,
  isOpen,
  searchInputRef,
  onToggleOpen,
  onOpenSearch,
  onSelectNode,
  onNodesMutated,
  onResetIgnored,
}: ExplorerProps) {
  const [searchQuery, setSearchQuery] = useState('')
  const [contextMenuProps, setContextMenuProps] = useState<ContextMenuProps>()
  const [allExpanded, setAllExpanded] = useState(false)

  const folderState = useMemo(() => {
    const state = FolderState.fromFileTree(fileTree)
    const stripped = state.name.replace(`${FileTree.ROOT_NAME}/`, '')
    const segments = stripped.split('/').filter(Boolean)
    state.name = segments[segments.length - 1] ?? (stripped || 'root')
    state.tag(TAGS.EXPANDED, VALUES.YES)
    return state
  }, [fileTree])

  useEffect(() => {
    folderState.untagAll(TAGS.SELECTED)
    if (selected !== undefined) {
      const names = FileTree.parentFolders(selected)
      names.shift()
      folderState.tagRecursive(names, TAGS.EXPANDED, VALUES.YES)
      names.push(selected.fileName)
      folderState.tagRecursive(names, TAGS.SELECTED, VALUES.YES)
      setTimeout(
        () =>
          document
            .getElementById(ID_PREFIX + selected.id.toString())
            ?.scrollIntoView({ behavior: 'smooth', block: 'nearest' }),
        60,
      )
    }

    folderState.untagAll(TAGS.HIGHLIGHTED)
    if (selected && selectedRelations) {
      const tagRelated = (node: XNode, tagValue: VALUES) => {
        const names = FileTree.parentFolders(node)
        names.shift()
        folderState.tagRecursive(names, TAGS.EXPANDED, VALUES.YES)
        names.push(node.fileName)
        folderState.tagRecursive(names, TAGS.HIGHLIGHTED, tagValue)
      }
      for (const item of selectedRelations.imports) {
        tagRelated(item.node, item.isMutual ? VALUES.BOTH : VALUES.IMPORT)
      }
      for (const item of selectedRelations.importedBy) {
        if (!item.isMutual) tagRelated(item.node, VALUES.DEPENDENT)
      }
    }
  }, [folderState, selected, selectedRelations])

  const searchResults = useMemo(
    () => searchFileNodes(fileNodes, searchQuery),
    [fileNodes, searchQuery],
  )

  function handleToggleExpandAll() {
    if (allExpanded) {
      folderState.untagAllFolders(TAGS.EXPANDED)
      folderState.tag(TAGS.EXPANDED, VALUES.YES)
      setAllExpanded(false)
    } else {
      folderState.tagAllFolders(TAGS.EXPANDED, VALUES.YES)
      setAllExpanded(true)
    }
  }

  function handleToggleFolderIgnore(targetFolder: FolderState<XNode>) {
    const shouldIgnore = !targetFolder.tags[TAGS.IGNORE]
    setNodesIgnored(targetFolder.allFiles(), shouldIgnore, nodesById)
    if (shouldIgnore) {
      targetFolder.tagAll(TAGS.IGNORE, VALUES.YES)
    } else {
      targetFolder.untagAll(TAGS.IGNORE)
    }
    onNodesMutated?.()
  }

  function handleResetIgnored() {
    folderState.untagAll(TAGS.IGNORE)
    onResetIgnored?.()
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
          <PanelLeftIcon className="w-3.5 h-3.5 text-slate-400 ml-0.5" />
        </button>
        <span className="w-px h-4 bg-white/10" aria-hidden="true" />
        <button
          type="button"
          onClick={onOpenSearch}
          title="Search files (/)"
          className="flex items-center justify-center w-8 h-8 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.07] transition-colors"
        >
          <SearchIcon className="w-3.5 h-3.5" />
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
              <ChevronsUpDownIcon className="w-3.5 h-3.5" />
            </button>
            <button
              type="button"
              onClick={onToggleOpen}
              title="Hide explorer (B)"
              className="flex items-center justify-center w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.07] transition-colors"
            >
              <PanelLeftIcon className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        {/* Search bar */}
        <div className="px-2.5 py-2 border-b border-white/[0.07]">
          <div className="relative flex items-center">
            <SearchIcon className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 pointer-events-none" />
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
                <XIcon className="w-3 h-3" />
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
                      } ${node.ignore ? 'opacity-40' : ''}`}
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
              folderState={folderState}
              depth={0}
              onSelectNode={onSelectNode}
              onRightClick={setContextMenuProps}
              onToggleIgnore={handleToggleFolderIgnore}
            />
          )}
        </div>

        {/* Footer: Legend & hidden reset */}
        <div className="px-3 py-2 border-t border-white/[0.08] bg-black/25 text-[10px] text-slate-400">
          {ignoredCount > 0 && (
            <div className="flex items-center justify-between mb-1.5 pb-1.5 border-b border-white/[0.07]">
              <span className="text-slate-400">
                <span className="font-mono text-slate-200">{ignoredCount}</span> hidden
              </span>
              <button
                type="button"
                onClick={handleResetIgnored}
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
          onClose={() => setContextMenuProps(undefined)}
          onToggleIgnore={handleToggleFolderIgnore}
        />
      )}
    </>
  )
}

interface ContextMenuProps {
  x: number
  y: number
  folderState: FolderState<XNode>
}

function ContextMenu({
  x,
  y,
  folderState,
  onClose,
  onToggleIgnore,
}: ContextMenuProps & {
  onClose: () => void
  onToggleIgnore: (folderState: FolderState<XNode>) => void
}) {
  const menuRef = useRef<HTMLDivElement>(null)
  useDismiss(menuRef, onClose)

  const isIgnored = Boolean(folderState.tags[TAGS.IGNORE])
  const isExpanded = Boolean(folderState.tags[TAGS.EXPANDED])

  return (
    <div
      ref={menuRef}
      role="menu"
      className="fixed z-50 min-w-[164px] p-1 rounded-xl hud-glass-strong text-xs text-slate-200 shadow-2xl"
      style={{ top: y, left: x }}
    >
      <div className="px-2.5 py-1 text-[10px] font-mono text-slate-500 truncate max-w-[200px] border-b border-white/[0.07] mb-1">
        {folderState.name}/
      </div>
      <button
        type="button"
        role="menuitem"
        onClick={() => {
          onToggleIgnore(folderState)
          onClose()
        }}
        className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg hover:bg-white/[0.08] text-left transition-colors"
      >
        {isIgnored ? (
          <>
            <EyeIcon className="w-3.5 h-3.5 text-cyan-400" />
            <span>Show folder</span>
          </>
        ) : (
          <>
            <EyeOffIcon className="w-3.5 h-3.5 text-slate-400" />
            <span>Hide folder</span>
          </>
        )}
      </button>
      <button
        type="button"
        role="menuitem"
        onClick={() => {
          if (isExpanded) {
            folderState.untagAllFolders(TAGS.EXPANDED)
          } else {
            folderState.tagAllFolders(TAGS.EXPANDED, VALUES.YES)
          }
          onClose()
        }}
        className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg hover:bg-white/[0.08] text-left transition-colors"
      >
        <ChevronsUpDownIcon className="w-3.5 h-3.5 text-slate-400" />
        <span>{isExpanded ? 'Collapse subtree' : 'Expand subtree'}</span>
      </button>
    </div>
  )
}

interface ExplorerFolderProps {
  folderState: FolderState<XNode>
  depth: number
  onSelectNode?: (node: XNode) => void
  onRightClick?: (props: ContextMenuProps) => void
  onToggleIgnore: (folderState: FolderState<XNode>) => void
}

function ExplorerFolder({
  folderState,
  depth,
  onSelectNode,
  onRightClick,
  onToggleIgnore,
}: ExplorerFolderProps) {
  const [, forceUpdate] = useForceUpdate()

  useEffect(() => folderState.registerListener('update', forceUpdate), [folderState, forceUpdate])

  const isExpanded = Boolean(folderState.tags[TAGS.EXPANDED])
  const isIgnored = Boolean(folderState.tags[TAGS.IGNORE])
  const hasSelectedDescendant = folderState.tags[TAGS.SELECTED] === VALUES.YES

  function handleContextMenu(e: React.MouseEvent<HTMLButtonElement>) {
    e.preventDefault()
    onRightClick?.({
      folderState,
      x: e.clientX,
      y: e.clientY,
    })
  }

  function handleToggleExpand() {
    if (isExpanded) {
      folderState.untagAllFolders(TAGS.EXPANDED)
    } else {
      folderState.tag(TAGS.EXPANDED, VALUES.YES)
    }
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
          onClick={handleToggleExpand}
          onContextMenu={handleContextMenu}
          className="flex items-center gap-1.5 flex-1 min-w-0 py-1 text-left cursor-pointer"
        >
          <span className="text-slate-500 shrink-0">
            {isExpanded ? (
              <ChevronDownIcon className="w-3 h-3" />
            ) : (
              <ChevronRightIcon className="w-3 h-3" />
            )}
          </span>
          {isExpanded ? (
            <FolderOpenIcon className="w-3.5 h-3.5 shrink-0" style={{ color: folderState.color }} />
          ) : (
            <FolderIcon className="w-3.5 h-3.5 shrink-0" style={{ color: folderState.color }} />
          )}
          <span className="text-xs font-mono truncate flex-1" title={folderState.name}>
            {folderState.name}
          </span>
        </button>
        <button
          type="button"
          onClick={() => onToggleIgnore(folderState)}
          title={isIgnored ? 'Show folder in graph' : 'Hide folder from graph'}
          className={`p-1 rounded hover:bg-white/10 text-slate-400 hover:text-white transition-opacity shrink-0 ${
            isIgnored ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'
          }`}
        >
          {isIgnored ? <EyeOffIcon className="w-3 h-3" /> : <EyeIcon className="w-3 h-3" />}
        </button>
      </div>

      {isExpanded && (
        <div className="relative flex flex-col">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute top-0 bottom-1 w-px bg-white/[0.06]"
            style={{ left: `${depth * 12 + 12}px` }}
          />
          {[...folderState.folders.values()].map((folder) => (
            <ExplorerFolder
              key={folder.name}
              folderState={folder}
              depth={depth + 1}
              onSelectNode={onSelectNode}
              onRightClick={onRightClick}
              onToggleIgnore={onToggleIgnore}
            />
          ))}
          {[...folderState.files.values()].map((file) => (
            <FileRow
              key={file.id}
              file={file}
              depth={depth + 1}
              logoColor={folderState.color}
              tags={folderState.fileTags[file.fileName]}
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
  tags,
  onClick,
}: {
  file: XNode
  depth: number
  logoColor: string
  tags?: Record<string, string>
  onClick: () => void
}) {
  const isSelected = tags?.[TAGS.SELECTED] === VALUES.YES
  const highlight = tags?.[TAGS.HIGHLIGHTED]
  const isIgnored = Boolean(file.ignore)

  let rowClass = 'text-slate-300 hover:bg-white/[0.06] hover:text-white'
  let indicator: React.ReactNode = null

  if (highlight === VALUES.IMPORT) {
    rowClass = 'bg-emerald-500/[0.13] text-emerald-100 hover:bg-emerald-500/[0.2]'
    indicator = <FlowIndicator dir="out" />
  } else if (highlight === VALUES.DEPENDENT) {
    rowClass = 'bg-amber-500/[0.13] text-amber-100 hover:bg-amber-500/[0.2]'
    indicator = <FlowIndicator dir="in" />
  } else if (highlight === VALUES.BOTH) {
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
