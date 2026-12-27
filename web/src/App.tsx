import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import ForceGraph, {
  type ForceGraphMethods,
  type LinkObject,
  type NodeObject,
} from 'react-force-graph-3d'
// @ts-expect-error three/examples/jsm lacks type declarations in this project
import { UnrealBloomPass } from 'three/examples/jsm/postprocessing/UnrealBloomPass.js'
// @ts-expect-error three/examples/jsm lacks type declarations in this project
import { CSS2DObject, CSS2DRenderer } from 'three/examples/jsm/renderers/CSS2DRenderer.js'
import { useForceUpdate } from './@utils/useForceUpdate.ts'
import { DragOverlay, FileDropScreen } from './components/FileDropScreen.tsx'
import { NodeInspector } from './components/NodeInspector.tsx'
import { SettingsDrawer } from './components/SettingsDrawer.tsx'
import { Toolbar } from './components/Toolbar.tsx'
import { Explorer } from './Explorer/Explorer.tsx'
import {
  computeGraphStats,
  escapeHtml,
  formatNodeDirPrefix,
  getLinkEndpointId,
  getNodeDisplayPath,
  getNodeRelations,
  getNodeRgba,
  isRealFileLink,
  isRealFileNode,
  setNodesIgnored,
} from './graphHelpers.ts'
import {
  countModifiedSettings,
  DEFAULT_SETTINGS,
  DOUBLE_CLICK_INTERVAL_MS,
  type GraphSettings,
} from './settings.ts'
import type { Graph } from './types.ts'
import { buildXGraph, type XLink, type XNode } from './XGraph.ts'

import './App.css'

// Reads graph JSON injected by internal/entropy/render.go into the embedded HTML.
function getInlineData(): Graph {
  const raw = document.getElementById('__dep_tree_data__')?.textContent
  if (!raw) return {} as Graph
  try {
    return JSON.parse(raw) as Graph
  } catch {
    return {} as Graph
  }
}

const CANVAS_BG = '#000003'
const ZOOM_FIT_DURATION_MS = 400
const DRAG_THRESHOLD_PX = 6
const EMPTY_NODES = new Set<XNode>()
const EMPTY_LINKS = new Set<XLink>()

/**
 * Wraps Three.js CSS2DRenderer so orphaned label elements are pruned on every render frame.
 * With `nodeThreeObjectExtend={true}`, three-forcegraph attaches CSS2DObjects as children
 * of the sphere Mesh, so `scene.remove(mesh)` never fires Three.js's `removed` event on
 * the child CSS2DObject, leaving stale DOM nodes stuck in `domElement`.
 */
function createCleanCSS2DRenderer(): CSS2DRenderer {
  const renderer = new CSS2DRenderer()
  const origRender = renderer.render.bind(renderer)
  renderer.render = (
    scene: {
      traverseVisible: (
        fn: (obj: { isCSS2DObject?: boolean; element?: HTMLElement }) => void,
      ) => void
    },
    camera: unknown,
  ) => {
    if (renderer.domElement.children.length > 0) {
      const active = new Set<HTMLElement>()
      scene.traverseVisible((obj) => {
        if (obj.isCSS2DObject && obj.element) active.add(obj.element)
      })
      for (const child of [...renderer.domElement.children]) {
        if (!active.has(child as HTMLElement)) child.remove()
      }
    }
    origRender(scene, camera)
  }
  return renderer
}

function GraphExplorer({ graphData }: { graphData: Graph }) {
  const { xGraph, nodes, fileTree } = useMemo(() => buildXGraph(graphData), [graphData])
  const fileNodes = useMemo(() => xGraph.nodes.filter(isRealFileNode), [xGraph])
  const extraRenderers = useMemo(() => [createCleanCSS2DRenderer()], [])
  const bloomPassRef = useRef<UnrealBloomPass | null>(null)

  const [selectedNode, setSelectedNode] = useState<XNode>()
  const [settings, setSettings] = useState<GraphSettings>(DEFAULT_SETTINGS)
  const [isExplorerOpen, setIsExplorerOpen] = useState(true)
  const [isSettingsOpen, setIsSettingsOpen] = useState(() => Boolean(xGraph.enableGui))
  const [updateForced, forceUpdate] = useForceUpdate()

  const graphRef = useRef<
    ForceGraphMethods<NodeObject<XNode>, LinkObject<XNode, XLink>> | undefined
  >(undefined)
  const graphContainerRef = useRef<HTMLDivElement>(null)
  const searchInputRef = useRef<HTMLInputElement>(null)
  const lastBackgroundClick = useRef(0)

  const selectedRelations = useMemo(
    () => (selectedNode ? getNodeRelations(selectedNode, nodes) : undefined),
    [selectedNode, nodes],
  )

  const highlightNodes = selectedRelations?.highlightNodes ?? EMPTY_NODES
  const highlightLinks = selectedRelations?.highlightLinks ?? EMPTY_LINKS

  // biome-ignore lint/correctness/useExhaustiveDependencies: re-compute after in-place node.ignore mutations
  const stats = useMemo(() => computeGraphStats(xGraph), [xGraph, updateForced])

  const modifiedSettingsCount = countModifiedSettings(settings)

  const updateSetting = useCallback(
    <K extends keyof GraphSettings>(key: K, value: GraphSettings[K]) => {
      setSettings((prev) => ({ ...prev, [key]: value }))
    },
    [],
  )

  const zoomToFit = useCallback(() => {
    graphRef.current?.zoomToFit(ZOOM_FIT_DURATION_MS, 48)
  }, [])

  const openSearch = useCallback(() => {
    setIsExplorerOpen(true)
    setTimeout(() => searchInputRef.current?.focus(), 40)
  }, [])

  const centerOnNode = useCallback(
    (node: XNode) => {
      const distance = settings.defaultDistance
      const { x = 1, y = 1, z = 1 } = node
      const hypot = Math.hypot(x, y, z) || 1
      const distRatio = 1 + distance / hypot

      graphRef.current?.cameraPosition(
        { x: x * distRatio, y: y * distRatio, z: z * distRatio },
        { x, y, z },
        900,
      )
    },
    [settings.defaultDistance],
  )

  const handleNodeClick = useCallback(
    (node: XNode) => {
      const isDeselecting = selectedNode?.id === node.id
      setSelectedNode(isDeselecting ? undefined : node)
      setIsSettingsOpen(false)
      if (!isDeselecting) {
        centerOnNode(node)
      }
    },
    [selectedNode, centerOnNode],
  )

  const handleResetIgnored = useCallback(() => {
    setNodesIgnored(fileNodes, false, nodes)
    forceUpdate()
  }, [fileNodes, nodes, forceUpdate])

  const handleBackgroundClick = useCallback(() => {
    const now = Date.now()
    if (selectedNode) {
      setSelectedNode(undefined)
    } else if (now - lastBackgroundClick.current < DOUBLE_CLICK_INTERVAL_MS) {
      zoomToFit()
    }
    lastBackgroundClick.current = now
  }, [selectedNode, zoomToFit])

  // Keyboard shortcuts
  useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      const target = e.target as HTMLElement | null
      const isTyping =
        target instanceof HTMLInputElement ||
        target instanceof HTMLTextAreaElement ||
        target?.isContentEditable

      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        openSearch()
        return
      }

      if (isTyping) return
      if (e.metaKey || e.ctrlKey || e.altKey) return

      switch (e.key) {
        case '/':
          e.preventDefault()
          openSearch()
          break
        case 'Escape':
          if (isSettingsOpen) {
            setIsSettingsOpen(false)
          } else if (selectedNode) {
            setSelectedNode(undefined)
          }
          break
        case 'b':
        case 'B':
          setIsExplorerOpen((prev) => !prev)
          break
        case 'f':
        case 'F':
          zoomToFit()
          break
        case 'c':
        case 'C':
          setSettings((prev) => ({ ...prev, highlightCycles: !prev.highlightCycles }))
          break
        case 'l':
        case 'L':
          setSettings((prev) => ({ ...prev, showLabels: !prev.showLabels }))
          break
        case 's':
        case 'S':
          setIsSettingsOpen((prev) => !prev)
          break
      }
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [isSettingsOpen, openSearch, selectedNode, zoomToFit])

  // Bloom post-processing
  useEffect(() => {
    const composer = graphRef.current?.postProcessingComposer()
    if (!composer) return
    if (!bloomPassRef.current) {
      bloomPassRef.current = new UnrealBloomPass()
    }
    const pass = bloomPassRef.current
    composer.removePass(pass)
    if (settings.bloomStrength > 0.001) {
      pass.strength = settings.bloomStrength
      pass.radius = settings.bloomRadius
      pass.threshold = settings.bloomThreshold
      composer.addPass(pass)
    }
  }, [settings.bloomRadius, settings.bloomStrength, settings.bloomThreshold])

  // Link force
  // biome-ignore lint/correctness/useExhaustiveDependencies: reheat after in-place link.ignore mutations
  useEffect(() => {
    graphRef.current
      ?.d3Force('link')
      ?.distance(() => settings.linkDistance)
      .strength((link: XLink) => {
        let f = settings.fileLinkStrength
        if (link.isDir) f = settings.dirLinkStrength
        if (link.isPackage) f = settings.packageLinkStrength
        if (link.ignore) f = 0
        const fromNode = nodes[getLinkEndpointId(link.from)]
        const toNode = nodes[getLinkEndpointId(link.to)]
        const minNeighbors = Math.min(
          fromNode?.neighbors?.length ?? 1,
          toNode?.neighbors?.length ?? 1,
        )
        return f / Math.max(minNeighbors, 1)
      })
    graphRef.current?.d3ReheatSimulation()
  }, [
    nodes,
    settings.dirLinkStrength,
    settings.fileLinkStrength,
    settings.linkDistance,
    settings.packageLinkStrength,
    updateForced,
  ])

  // Charge (repulsion) force
  // biome-ignore lint/correctness/useExhaustiveDependencies: reheat after in-place node.ignore mutations
  useEffect(() => {
    graphRef.current?.d3Force('charge')?.strength((node: XNode) => {
      let f = settings.fileNodeRepulsion
      if (node.isDir) f = settings.dirNodeRepulsion
      if (node.isPackage) f = settings.packageNodeRepulsion
      if (node.ignore) f = 0
      return -f
    })
    graphRef.current?.d3ReheatSimulation()
  }, [
    settings.dirNodeRepulsion,
    settings.fileNodeRepulsion,
    settings.packageNodeRepulsion,
    updateForced,
  ])

  // Suppress sub-threshold pointer jitter while pressed so slight mouse movement
  // during a click doesn't trigger DragControls or swallow onNodeClick/onBackgroundClick.
  useEffect(() => {
    const container = graphContainerRef.current
    if (!container) return

    let downPos: { x: number; y: number } | null = null
    let dragExceeded = false

    const handlePointerDown = (e: PointerEvent) => {
      downPos = { x: e.clientX, y: e.clientY }
      dragExceeded = false
    }

    const handlePointerMove = (e: PointerEvent) => {
      if (!downPos || dragExceeded) return
      if (e.buttons === 0) {
        downPos = null
        return
      }
      if (Math.hypot(e.clientX - downPos.x, e.clientY - downPos.y) < DRAG_THRESHOLD_PX) {
        e.stopPropagation()
      } else {
        dragExceeded = true
      }
    }

    const reset = () => {
      downPos = null
      dragExceeded = false
    }

    container.addEventListener('pointerdown', handlePointerDown, true)
    container.addEventListener('pointermove', handlePointerMove, true)
    window.addEventListener('pointerup', reset, true)
    window.addEventListener('pointercancel', reset, true)
    return () => {
      container.removeEventListener('pointerdown', handlePointerDown, true)
      container.removeEventListener('pointermove', handlePointerMove, true)
      window.removeEventListener('pointerup', reset, true)
      window.removeEventListener('pointercancel', reset, true)
    }
  }, [])

  // Initial camera fit once simulation settles slightly
  useEffect(() => {
    const timer = setTimeout(zoomToFit, 900)
    return () => clearTimeout(timer)
  }, [zoomToFit])

  // biome-ignore lint/correctness/useExhaustiveDependencies: new callback identity forces three-forcegraph to refresh materials after in-place node.ignore mutations
  const colorNode = useCallback(
    (node: XNode) => {
      let alpha = settings.nodeAlpha
      if (highlightNodes.size > 0 && !highlightNodes.has(node)) {
        alpha = settings.unselectedNodeAlpha
      }
      if (node.ignore) {
        alpha = settings.ignoredNodeAlpha
      }
      return getNodeRgba(node, alpha)
    },
    [
      highlightNodes,
      settings.ignoredNodeAlpha,
      settings.nodeAlpha,
      settings.unselectedNodeAlpha,
      updateForced,
    ],
  )

  // biome-ignore lint/correctness/useExhaustiveDependencies: new callback identity forces three-forcegraph to refresh materials after in-place link.ignore mutations
  const colorLink = useCallback(
    (link: XLink) => {
      if (link.ignore) {
        return `rgba(226, 232, 240, ${settings.ignoredLinkAlpha})`
      }
      let alpha = settings.linkAlpha
      if (highlightLinks.size > 0 && !highlightLinks.has(link)) {
        alpha = settings.unselectedLinkAlpha
      }
      if (link.isCyclic && settings.highlightCycles) {
        return `rgba(251, 113, 133, ${Math.max(alpha, 0.85)})`
      }
      if (highlightLinks.has(link) && selectedNode) {
        const fromId = getLinkEndpointId(link.from)
        const toId = getLinkEndpointId(link.to)
        if (link.isCyclic) return 'rgba(251, 113, 133, 0.92)'
        if (fromId === selectedNode.id) return 'rgba(52, 211, 153, 0.82)'
        if (toId === selectedNode.id) return 'rgba(251, 191, 36, 0.82)'
      }
      return `rgba(226, 232, 240, ${alpha})`
    },
    [
      highlightLinks,
      selectedNode,
      settings.highlightCycles,
      settings.ignoredLinkAlpha,
      settings.linkAlpha,
      settings.unselectedLinkAlpha,
      updateForced,
    ],
  )

  // biome-ignore lint/correctness/useExhaustiveDependencies: new callback identity forces three-forcegraph to refresh links after in-place link.ignore mutations
  const isHighlightedLink = useCallback(
    (link: XLink) =>
      !link.ignore && (highlightLinks.has(link) || (link.isCyclic && settings.highlightCycles)),
    [highlightLinks, settings.highlightCycles, updateForced],
  )

  const linkWidth = useCallback(
    (link: XLink) => (isHighlightedLink(link) ? settings.linkHighlightWidth : settings.linkWidth),
    [isHighlightedLink, settings.linkHighlightWidth, settings.linkWidth],
  )

  const linkDirectionalParticles = useCallback(
    (link: XLink) => (isHighlightedLink(link) ? 2 : 0),
    [isHighlightedLink],
  )

  const nodeThreeObject = useCallback(
    (node: XNode) => {
      if (!settings.showLabels || !highlightNodes.has(node) || !isRealFileNode(node)) {
        return undefined
      }
      const isPrimary = selectedNode?.id === node.id
      const el = document.createElement('div')
      el.className = isPrimary ? 'nodeLabelSelected nodeLabelSelectedPrimary' : 'nodeLabelSelected'

      const dot = document.createElement('span')
      dot.className = 'nodeLabelDot'
      dot.style.backgroundColor = getNodeRgba(node, 1)

      const label = document.createElement('span')
      label.textContent = isPrimary ? getNodeDisplayPath(node) : node.fileName

      el.appendChild(dot)
      el.appendChild(label)
      return new CSS2DObject(el)
    },
    [highlightNodes, selectedNode, settings.showLabels],
  )

  const renderNodeTooltip = useCallback(
    (node: XNode) => {
      if (selectedNode && settings.showLabels && highlightNodes.has(node)) {
        return ''
      }
      const dotColor = getNodeRgba(node, 1)
      const dir = escapeHtml(formatNodeDirPrefix(node.dirName))
      const file = escapeHtml(node.fileName)
      const pkg = node.group
        ? `<span class="nodeTooltipPill">pkg: ${escapeHtml(node.group)}</span>`
        : ''
      const entry = node.isEntrypoint
        ? `<span class="nodeTooltipPill nodeTooltipEntry">entrypoint</span>`
        : ''

      return `
        <div class="nodeLabel">
          <div class="nodeTooltipHeader">
            <span class="nodeLabelDot" style="background:${dotColor};box-shadow:0 0 8px ${dotColor}"></span>
            <span class="nodeTooltipDir">${dir}</span><span class="nodeTooltipFile">${file}</span>
          </div>
          <div class="nodeTooltipMeta">
            <span class="nodeTooltipPill">${node.loc.toLocaleString()} LOC</span>
            ${pkg}
            ${entry}
          </div>
        </div>
      `
    },
    [highlightNodes, selectedNode, settings.showLabels],
  )

  return (
    <>
      <div ref={graphContainerRef} className="w-full h-full">
        <ForceGraph
          ref={graphRef}
          extraRenderers={extraRenderers}
          graphData={xGraph}
          backgroundColor={CANVAS_BG}
          showNavInfo={false}
          nodeResolution={settings.nodeResolution}
          onBackgroundClick={handleBackgroundClick}
          nodeLabel={renderNodeTooltip}
          nodeThreeObject={nodeThreeObject}
          nodeThreeObjectExtend={true}
          nodeVal={'size' satisfies keyof XNode}
          nodeVisibility={isRealFileNode}
          nodeColor={colorNode}
          nodeOpacity={1}
          onNodeClick={handleNodeClick}
          linkDirectionalArrowLength={4}
          linkDirectionalArrowRelPos={1}
          linkColor={colorLink}
          linkDirectionalArrowColor={colorLink}
          linkSource={'from' satisfies keyof XLink}
          linkTarget={'to' satisfies keyof XLink}
          linkVisibility={isRealFileLink}
          linkWidth={linkWidth}
          linkDirectionalParticles={linkDirectionalParticles}
          linkDirectionalParticleWidth={settings.linkHighlightWidth}
        />
      </div>

      <Explorer
        fileTree={fileTree}
        fileNodes={fileNodes}
        nodesById={nodes}
        selected={selectedNode}
        selectedRelations={selectedRelations}
        ignoredCount={stats.ignoredCount}
        isOpen={isExplorerOpen}
        searchInputRef={searchInputRef}
        onToggleOpen={() => setIsExplorerOpen((prev) => !prev)}
        onOpenSearch={openSearch}
        onSelectNode={handleNodeClick}
        onNodesMutated={forceUpdate}
        onResetIgnored={handleResetIgnored}
      />

      <Toolbar
        stats={stats}
        highlightCycles={settings.highlightCycles}
        showLabels={settings.showLabels}
        isSettingsOpen={isSettingsOpen}
        modifiedSettingsCount={modifiedSettingsCount}
        onToggleCycles={() => updateSetting('highlightCycles', !settings.highlightCycles)}
        onToggleLabels={() => updateSetting('showLabels', !settings.showLabels)}
        onZoomToFit={zoomToFit}
        onToggleSettings={() => setIsSettingsOpen((prev) => !prev)}
      />

      {isSettingsOpen ? (
        <SettingsDrawer
          settings={settings}
          modifiedCount={modifiedSettingsCount}
          onChange={updateSetting}
          onReset={() => setSettings(DEFAULT_SETTINGS)}
          onReheat={() => graphRef.current?.d3ReheatSimulation()}
          onClose={() => setIsSettingsOpen(false)}
        />
      ) : (
        selectedNode &&
        selectedRelations && (
          <NodeInspector
            node={selectedNode}
            relations={selectedRelations}
            onClose={() => setSelectedNode(undefined)}
            onFocusNode={centerOnNode}
            onSelectNode={handleNodeClick}
          />
        )
      )}
    </>
  )
}

function App() {
  const [graphData, setGraphData] = useState<Graph>(getInlineData)
  const [isDragging, setIsDragging] = useState(false)
  const [forceRemountKey, setForceRemountKey] = useState(0)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)
  const dragDepthRef = useRef(0)

  const handleFilePicked = useCallback(async (file: File | undefined) => {
    if (!file) return
    try {
      const data = JSON.parse(await file.text()) as Graph
      if (!Array.isArray(data?.nodes) || !Array.isArray(data?.links)) {
        throw new Error('Invalid graph JSON: expected "nodes" and "links" arrays.')
      }
      setGraphData(data)
      setForceRemountKey((x) => x + 1)
      setErrorMessage(null)
    } catch (e) {
      console.error('Failed to read file:', e)
      setErrorMessage(e instanceof Error ? e.message : String(e))
    }
  }, [])

  useEffect(() => {
    function handleDragEnter(e: DragEvent) {
      e.preventDefault()
      dragDepthRef.current += 1
      setIsDragging(true)
    }

    function handleDragOver(e: DragEvent) {
      e.preventDefault()
    }

    function handleDragLeave(e: DragEvent) {
      e.preventDefault()
      dragDepthRef.current = Math.max(0, dragDepthRef.current - 1)
      if (dragDepthRef.current === 0) {
        setIsDragging(false)
      }
    }

    function handleDrop(e: DragEvent) {
      e.preventDefault()
      dragDepthRef.current = 0
      setIsDragging(false)
      void handleFilePicked(e.dataTransfer?.files[0])
    }

    window.addEventListener('dragenter', handleDragEnter)
    window.addEventListener('dragover', handleDragOver)
    window.addEventListener('dragleave', handleDragLeave)
    window.addEventListener('drop', handleDrop)
    return () => {
      window.removeEventListener('dragenter', handleDragEnter)
      window.removeEventListener('dragover', handleDragOver)
      window.removeEventListener('dragleave', handleDragLeave)
      window.removeEventListener('drop', handleDrop)
    }
  }, [handleFilePicked])

  const hasGraph = Boolean(graphData.nodes?.length) && !errorMessage

  return (
    <main className="fixed inset-0 w-full h-full bg-[#03050c] overflow-hidden">
      {hasGraph ? (
        <GraphExplorer key={forceRemountKey} graphData={graphData} />
      ) : (
        <FileDropScreen errorMessage={errorMessage} onFilePicked={handleFilePicked} />
      )}
      {isDragging && <DragOverlay />}
    </main>
  )
}

export default App
