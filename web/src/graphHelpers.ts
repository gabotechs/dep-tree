import { HSVtoRGB } from './@utils/HSVtoRGB.ts'
import type { XGraph, XLink, XNode } from './XGraph.ts'

export function isRealFileNode(node: XNode): boolean {
  return !node.isDir && !node.isPackage
}

export function isRealFileLink(link: XLink): boolean {
  return !link.isDir && !link.isPackage
}

/**
 * Resolves a link endpoint to its numeric node ID.
 * Handles both raw numeric IDs and d3-force mutated node object references.
 */
export function getLinkEndpointId(endpoint: number | XNode): number {
  return typeof endpoint === 'object' && endpoint !== null ? endpoint.id : endpoint
}

export function getNodeRgba(node: XNode, alpha = 1): string {
  const { h, s, v } =
    node.isEntrypoint || node.__color === undefined ? { h: 0, s: 0, v: 1 } : node.__color
  const [r, g, b] = HSVtoRGB(h, s, v)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

export function formatNodeDirPrefix(dirName: string): string {
  return dirName === './' || dirName === '.\\' ? '' : dirName
}

export function getNodeDisplayPath(node: XNode): string {
  return `${formatNodeDirPrefix(node.dirName)}${node.fileName}`
}

export interface GraphStats {
  fileCount: number
  linkCount: number
  cycleCount: number
  totalLoc: number
  ignoredCount: number
}

export function computeGraphStats(xGraph: XGraph): GraphStats {
  let fileCount = 0
  let totalLoc = 0
  let ignoredCount = 0

  for (const node of xGraph.nodes) {
    if (!isRealFileNode(node)) continue
    fileCount++
    totalLoc += node.loc
    if (node.ignore) ignoredCount++
  }

  let linkCount = 0
  let cycleCount = 0
  for (const link of xGraph.links) {
    if (!isRealFileLink(link)) continue
    linkCount++
    if (link.isCyclic) cycleCount++
  }

  return { fileCount, linkCount, cycleCount, totalLoc, ignoredCount }
}

export interface NodeRelationItem {
  node: XNode
  isCyclic: boolean
  isMutual: boolean
}

export interface NodeRelations {
  imports: NodeRelationItem[]
  importedBy: NodeRelationItem[]
  cyclicCount: number
  highlightNodes: Set<XNode>
  highlightLinks: Set<XLink>
}

export function getNodeRelations(selected: XNode, nodesById: Record<number, XNode>): NodeRelations {
  const highlightNodes = new Set<XNode>([selected])
  const highlightLinks = new Set<XLink>()
  const outMap = new Map<number, { node: XNode; isCyclic: boolean }>()
  const inMap = new Map<number, { node: XNode; isCyclic: boolean }>()
  let cyclicCount = 0

  for (const link of selected.links ?? []) {
    if (!isRealFileLink(link)) continue
    const fromId = getLinkEndpointId(link.from)
    const toId = getLinkEndpointId(link.to)

    highlightLinks.add(link)
    if (link.isCyclic) cyclicCount++

    if (fromId === selected.id && toId !== selected.id) {
      const target = nodesById[toId]
      if (target && isRealFileNode(target)) {
        highlightNodes.add(target)
        const existing = outMap.get(toId)
        outMap.set(toId, { node: target, isCyclic: Boolean(existing?.isCyclic || link.isCyclic) })
      }
    }

    if (toId === selected.id && fromId !== selected.id) {
      const source = nodesById[fromId]
      if (source && isRealFileNode(source)) {
        highlightNodes.add(source)
        const existing = inMap.get(fromId)
        inMap.set(fromId, { node: source, isCyclic: Boolean(existing?.isCyclic || link.isCyclic) })
      }
    }
  }

  const sortByPath = (a: NodeRelationItem, b: NodeRelationItem) => {
    if (a.isCyclic !== b.isCyclic) return a.isCyclic ? -1 : 1
    return getNodeDisplayPath(a.node).localeCompare(getNodeDisplayPath(b.node))
  }

  const imports: NodeRelationItem[] = [...outMap.values()]
    .map((item) => ({ ...item, isMutual: inMap.has(item.node.id) }))
    .sort(sortByPath)

  const importedBy: NodeRelationItem[] = [...inMap.values()]
    .map((item) => ({ ...item, isMutual: outMap.has(item.node.id) }))
    .sort(sortByPath)

  return {
    imports,
    importedBy,
    cyclicCount,
    highlightNodes,
    highlightLinks,
  }
}

export function searchFileNodes(fileNodes: XNode[], rawQuery: string, limit = 80): XNode[] {
  const query = rawQuery.trim().toLowerCase()
  if (!query) return []

  const scored: { node: XNode; score: number }[] = []

  for (const node of fileNodes) {
    const fileNameLower = node.fileName.toLowerCase()
    const fullPathLower = getNodeDisplayPath(node).toLowerCase()
    const groupLower = (node.group ?? '').toLowerCase()

    let score = -1
    if (fileNameLower === query) {
      score = 0
    } else if (fileNameLower.startsWith(query)) {
      score = 1
    } else if (fileNameLower.includes(query)) {
      score = 2
    } else if (fullPathLower.includes(query)) {
      score = 3
    } else if (groupLower.includes(query)) {
      score = 4
    }

    if (score >= 0) {
      scored.push({ node, score })
    }
  }

  scored.sort((a, b) => {
    if (a.score !== b.score) return a.score - b.score
    return getNodeDisplayPath(a.node).localeCompare(getNodeDisplayPath(b.node))
  })

  return scored.slice(0, limit).map((s) => s.node)
}

export function escapeHtml(input: string): string {
  return input
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

export function formatCompactNumber(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`
  if (n >= 10_000) return `${(n / 1_000).toFixed(1)}k`
  return n.toLocaleString()
}

/**
 * Sets `ignore` on the given nodes and recalculates `link.ignore` across
 * touching links so a link is ignored iff either endpoint is ignored.
 */
export function setNodesIgnored(
  targetNodes: Iterable<XNode>,
  ignored: boolean,
  nodesById: Record<number, XNode>,
): void {
  const touchedLinks = new Set<XLink>()
  for (const node of targetNodes) {
    node.ignore = ignored
    for (const link of node.links ?? []) {
      touchedLinks.add(link)
    }
  }
  for (const link of touchedLinks) {
    const fromNode = nodesById[getLinkEndpointId(link.from)]
    const toNode = nodesById[getLinkEndpointId(link.to)]
    link.ignore = Boolean(fromNode?.ignore || toNode?.ignore)
  }
}
