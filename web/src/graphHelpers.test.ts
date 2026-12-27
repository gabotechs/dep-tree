import { describe, expect, test } from 'vitest'
import {
  computeGraphStats,
  escapeHtml,
  getNodeRelations,
  isLinkIgnored,
  isRealFileNode,
  searchFileNodes,
} from './graphHelpers.ts'
import type { Graph, Node } from './types.ts'
import { buildXGraph, type XNode } from './XGraph.ts'

function makeNode(
  id: number,
  fileName: string,
  dir: string,
  loc: number,
  extra?: Partial<Node>,
): Node {
  const dirName = dir ? `${dir}/` : './'
  const pathBuf = dir ? ['repo', dir, fileName] : ['repo', fileName]
  return {
    id,
    isEntrypoint: false,
    fileName,
    pathBuf,
    group: dir || 'main',
    dirName,
    loc,
    size: 2,
    ...extra,
  }
}

function sampleGraph(): Graph {
  return {
    enableGui: false,
    nodes: [
      makeNode(1, 'main.go', '', 20, { isEntrypoint: true }),
      makeNode(2, 'server.go', 'cmd', 150, { size: 8 }),
      makeNode(3, 'router.go', 'cmd', 80, { size: 5 }),
      makeNode(4, 'helpers.ts', 'web', 45, { size: 3 }),
      makeNode(5, 'cmd_utils.go', 'internal', 30),
      makeNode(6, 'my_cmd.go', 'internal', 25),
    ],
    links: [
      { from: 1, to: 2, isCyclic: false },
      { from: 2, to: 3, isCyclic: false },
      { from: 3, to: 2, isCyclic: true },
      { from: 2, to: 4, isCyclic: false },
    ],
  }
}

describe('graphHelpers', () => {
  test('computeGraphStats ignores virtual dir/package nodes and links', () => {
    const { xGraph } = buildXGraph(sampleGraph())

    expect(computeGraphStats(xGraph)).toEqual({
      fileCount: 6,
      linkCount: 4,
      cycleCount: 1,
      totalLoc: 350,
    })
  })

  test('getNodeRelations separates imports, importedBy, mutuals, cycles, and object endpoints', () => {
    const { xGraph, nodes } = buildXGraph(sampleGraph())
    // Simulate d3-force mutating link endpoints from numeric IDs to node objects
    const cyclicLink = xGraph.links.find((l) => l.from === 3 && l.to === 2)
    if (!cyclicLink) throw new Error('expected cyclic link 3 -> 2')
    ;(cyclicLink as unknown as { from: XNode; to: XNode }).from = nodes[3]
    ;(cyclicLink as unknown as { from: XNode; to: XNode }).to = nodes[2]

    const relations = getNodeRelations(nodes[2], nodes)

    expect(relations.imports.map((i) => [i.node.fileName, i.isMutual, i.isCyclic])).toEqual([
      ['router.go', true, false],
      ['helpers.ts', false, false],
    ])
    expect(relations.importedBy.map((i) => [i.node.fileName, i.isMutual, i.isCyclic])).toEqual([
      ['router.go', true, true],
      ['main.go', false, false],
    ])
    expect(relations.cyclicCount).toBe(1)
    expect(relations.highlightNodes.size).toBe(4)
    expect(relations.highlightLinks.size).toBe(4)
  })

  test('searchFileNodes ranks filename prefix > filename substring > directory path', () => {
    const { xGraph } = buildXGraph(sampleGraph())
    const fileNodes = xGraph.nodes.filter(isRealFileNode)

    expect(searchFileNodes(fileNodes, 'cmd').map((n) => n.fileName)).toEqual([
      'cmd_utils.go',
      'my_cmd.go',
      'router.go',
      'server.go',
    ])
    expect(searchFileNodes(fileNodes, '   ')).toEqual([])
  })

  test('escapeHtml neutralizes HTML characters', () => {
    expect(escapeHtml('<script>"a&b\'</script>')).toBe(
      '&lt;script&gt;&quot;a&amp;b&#39;&lt;/script&gt;',
    )
  })

  test('isLinkIgnored is true iff either endpoint is ignored (IDs or mutated node objects)', () => {
    const { xGraph, nodes } = buildXGraph(sampleGraph())
    const link2To3 = xGraph.links.find((l) => l.from === 2 && l.to === 3)
    if (!link2To3) throw new Error('expected link 2 -> 3')

    expect(isLinkIgnored(link2To3, new Set())).toBe(false)
    expect(isLinkIgnored(link2To3, new Set([2]))).toBe(true)

    ;(link2To3 as unknown as { from: XNode; to: XNode }).from = nodes[2]
    ;(link2To3 as unknown as { from: XNode; to: XNode }).to = nodes[3]

    expect(isLinkIgnored(link2To3, new Set([3]))).toBe(true)
    expect(isLinkIgnored(link2To3, new Set([1]))).toBe(false)
  })
})
