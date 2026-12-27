import { hashInt } from './@utils/hashInt.ts'
import { type ColoredFileLeaf, color } from './color.ts'
import { FileTree } from './FileTree.ts'
import type { Graph, Link, Node } from './types.ts'

export interface XLink extends Link {
  isDir?: boolean
  isPackage?: boolean
  ignore?: boolean
}

export interface XNode extends Node, ColoredFileLeaf {
  neighbors?: XNode[]
  links?: XLink[]
  x?: number
  y?: number
  z?: number
  isDir?: boolean
  isPackage?: boolean
  ignore?: boolean
}

export interface XGraph extends Graph {
  nodes: XNode[]
  links: XLink[]
}

enum VirtualDirMode {
  /** Does not create any virtual dir node */
  IGNORE,
  /** creates just virtual dirs for the immediate folder where the nodes are */
  ONLY_ONE,
  /** creates one virtual dir for each parent folder that a node has */
  ALL,
}

const VIRTUAL_DIR_MODE: VirtualDirMode = VirtualDirMode.ONLY_ONE

/**
 * Processes the graph performing some operations like:
 * - storing the nodes in a Record format
 * - adding Folder and Package nodes
 * - coloring the nodes
 *
 * Shallow-clones the input nodes/links so repeated calls never mutate the caller's graph.
 */
export function buildXGraph(graph: Graph) {
  // Shallow-clone nodes and links so StrictMode double-invocation or re-mounts
  // never duplicate virtual dir/package nodes or cross-links.
  const clonedNodes: XNode[] = graph.nodes.map((node) => ({ ...node }))
  const clonedLinks: XLink[] = graph.links.map((link) => ({ ...link }))
  const xGraph: XGraph = {
    ...graph,
    nodes: clonedNodes,
    links: clonedLinks,
  }

  // Build a record of nodes. This will be useful across the application for accessing
  // a node given its id in O(1) time.
  const nodes: Record<number, XNode> = {}
  for (const node of xGraph.nodes) {
    nodes[node.id] = node
  }

  // Build the FileTree with all the nodes.
  const fileTree = FileTree.root<XNode>()
  for (const node of xGraph.nodes) {
    fileTree.pushNode(node)
  }
  fileTree.squash()
  fileTree.order()
  color(fileTree)

  // Check if there are more than one groups in all the nodes.
  const groups = new Set<string>()
  for (const node of Object.values(nodes)) {
    groups.add(node.group ?? '')
    if (groups.size > 1) break
  }
  const needsToAddGroups = groups.size > 1

  // Create virtual nodes representing folders and packages, so that additional forces are applied
  // between nodes within the same folder/package. This will artificially concentrate related files
  // together, and will stabilize the visualization.
  for (const node of Object.values(nodes)) {
    if (needsToAddGroups) {
      // Add the groups as virtual nodes if more than 1 group
      const groupId = hashInt(`__dep_tree_group__${node.group}`)
      if (!(groupId in nodes)) {
        nodes[groupId] = newGroupNode(groupId)
        xGraph.nodes.push(nodes[groupId])
      }
      xGraph.links.push(newGroupLink(node.id, groupId))
    }

    if (VIRTUAL_DIR_MODE === VirtualDirMode.IGNORE) {
      // Nothing to do here
    } else if (VIRTUAL_DIR_MODE === VirtualDirMode.ONLY_ONE) {
      const folderName = FileTree.parentFolders(node).join('/')
      const folderId = hashInt(`__dep_tree_folder__${folderName}`)
      if (!(folderId in nodes)) {
        nodes[folderId] = newDirNode(folderId)
        xGraph.nodes.push(nodes[folderId])
      }
      xGraph.links.push(newFolderLink(node.id, folderId))
    } else if (VIRTUAL_DIR_MODE === VirtualDirMode.ALL) {
      let acc: string | null = null
      for (const folderName of FileTree.parentFolders(node)) {
        // All the nodes in the graph are children of the root node, so
        // adding a virtual node for the root node will just squash all nodes together
        // which does not add value.
        if (folderName.startsWith(FileTree.ROOT_NAME)) {
          continue
        }
        // Some folder names might be repeated, instead of forming the node id based on
        // the folder name, concatenate all the folder names up to the top level one.
        acc = acc == null ? folderName : `${acc}/${folderName}`
        const folderId = hashInt(`__dep_tree_folder__${folderName}`)
        if (!(folderId in nodes)) {
          nodes[folderId] = newDirNode(folderId)
          xGraph.nodes.push(nodes[folderId])
        }
        xGraph.links.push(newFolderLink(node.id, folderId))
      }
    }
  }

  // Cross-link nodes and edges. Needed for the rendering library to work.
  xGraph.links.forEach((link) => {
    const a = nodes[link.from]
    const b = nodes[link.to]
    if (!a || !b) return
    a.neighbors ??= []
    b.neighbors ??= []
    a.neighbors.push(b)
    b.neighbors.push(a)

    a.links ??= []
    b.links ??= []
    a.links.push(link)
    b.links.push(link)
  })

  return { xGraph, nodes, fileTree }
}

function newDirNode(id: number): XNode {
  return {
    id,
    isDir: true,
    // below are just defaults
    dirName: '',
    fileName: '',
    isEntrypoint: false,
    isPackage: false,
    loc: 0,
    pathBuf: [],
    size: 0,
  }
}

function newGroupNode(id: number): XNode {
  return {
    id,
    isPackage: true,
    // below are just defaults
    dirName: '',
    fileName: '',
    isEntrypoint: false,
    isDir: false,
    loc: 0,
    pathBuf: [],
    size: 0,
  }
}

function newFolderLink(nodeId: number, folderId: number): XLink {
  return {
    from: nodeId,
    to: folderId,
    isDir: true,
    // below are just defaults
    isCyclic: false,
    isPackage: false,
  }
}

function newGroupLink(nodeId: number, folderId: number): XLink {
  return {
    from: nodeId,
    to: folderId,
    isPackage: true,
    // below are just defaults
    isCyclic: false,
    isDir: false,
  }
}
