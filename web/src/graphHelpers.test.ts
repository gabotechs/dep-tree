import { describe, expect, test } from 'vitest'
import {
  computeGraphStats,
  escapeHtml,
  getNodeRelations,
  isRealFileNode,
  searchFileNodes,
  setNodesIgnored,
} from './graphHelpers.ts'
import type { Graph } from './types.ts'
import { buildXGraph, type XNode } from './XGraph.ts'

function sampleGraph(): Graph {
  return {
    enableGui: false,
    nodes: [
      {
        id: 1,
        isEntrypoint: true,
        fileName: 'main.go',
        pathBuf: ['repo', 'main.go'],
        group: 'main',
        dirName: './',
        loc: 20,
        size: 2,
      },
      {
        id: 2,
        isEntrypoint: false,
        fileName: 'server.go',
        pathBuf: ['repo', 'cmd', 'server.go'],
        group: 'cmd',
        dirName: 'cmd/',
        loc: 150,
        size: 8,
      },
      {
        id: 3,
        isEntrypoint: false,
        fileName: 'router.go',
        pathBuf: ['repo', 'cmd', 'router.go'],
        group: 'cmd',
        dirName: 'cmd/',
        loc: 80,
        size: 5,
      },
      {
        id: 4,
        isEntrypoint: false,
        fileName: 'helpers.ts',
        pathBuf: ['repo', 'web', 'helpers.ts'],
        group: 'web',
        dirName: 'web/',
        loc: 45,
        size: 3,
      },
      {
        id: 5,
        isEntrypoint: false,
        fileName: 'cmd_utils.go',
        pathBuf: ['repo', 'internal', 'cmd_utils.go'],
        group: 'internal',
        dirName: 'internal/',
        loc: 30,
        size: 2,
      },
      {
        id: 6,
        isEntrypoint: false,
        fileName: 'my_cmd.go',
        pathBuf: ['repo', 'internal', 'my_cmd.go'],
        group: 'internal',
        dirName: 'internal/',
        loc: 25,
        size: 2,
      },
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
    const { xGraph, nodes } = buildXGraph(sampleGraph())
    nodes[4].ignore = true

    expect(computeGraphStats(xGraph)).toEqual({
      fileCount: 6,
      linkCount: 4,
      cycleCount: 1,
      totalLoc: 350,
      ignoredCount: 1,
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

  test('setNodesIgnored keeps links ignored while either endpoint stays ignored', () => {
    const { xGraph, nodes } = buildXGraph(sampleGraph())
    const link2To3 = xGraph.links.find((l) => l.from === 2 && l.to === 3)
    if (!link2To3) throw new Error('expected link 2 -> 3')
    ;(link2To3 as unknown as { from: XNode; to: XNode }).from = nodes[2]
    ;(link2To3 as unknown as { from: XNode; to: XNode }).to = nodes[3]

    setNodesIgnored([nodes[2], nodes[3]], true, nodes)
    expect(nodes[2].ignore).toBe(true)
    expect(nodes[3].ignore).toBe(true)
    expect(link2To3.ignore).toBe(true)

    // Un-ignoring only node 2 keeps link 2->3 ignored because node 3 is still ignored
    setNodesIgnored([nodes[2]], false, nodes)
    expect(nodes[2].ignore).toBe(false)
    expect(link2To3.ignore).toBe(true)

    // Un-ignoring node 3 restores link 2->3
    setNodesIgnored([nodes[3]], false, nodes)
    expect(link2To3.ignore).toBe(false)
  })
})
