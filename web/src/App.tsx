import { useCallback, useEffect, useMemo, useState, type DragEvent } from 'react'
import {
  Background,
  Controls,
  MiniMap,
  ReactFlow,
  ReactFlowProvider,
  addEdge,
  applyEdgeChanges,
  applyNodeChanges,
  useReactFlow,
  type Connection,
  type Edge,
  type EdgeChange,
  type Node,
  type NodeChange,
} from '@xyflow/react'
import {
  AlertTriangle,
  CheckCircle2,
  FolderOpen,
  LayoutGrid,
  Play,
  Plus,
  Save,
  Workflow,
  X,
} from 'lucide-react'
import { api } from './api/client'
import { BottomDrawer, type AssetOpenRequest, type DrawerTab } from './components/BottomDrawer'
import { Inspector } from './components/Inspector'
import { PALETTE_DND_MIME, Palette, type PaletteDragPayload } from './components/Palette'
import { StudioNode, type StudioFlowNodeData } from './components/StudioNode'
import type {
  BundleFile,
  Catalog,
  ComponentSpec,
  Diagnostic,
  EIPSpec,
  MediationProject,
  Position,
  RouteModel,
  SiroqTestResult,
  StudioNodeModel,
} from './types/studio'
import { autoLayoutRoute } from './utils/layout'

const nodeTypes = { studioNode: StudioNode }

export default function App() {
  return (
    <ReactFlowProvider>
      <StudioApp />
    </ReactFlowProvider>
  )
}

function StudioApp() {
  const { screenToFlowPosition } = useReactFlow()

  const [catalog, setCatalog] = useState<Catalog>({ components: [], eips: [] })
  const [project, setProject] = useState<MediationProject | null>(null)
  const [activeRouteId, setActiveRouteId] = useState<string>('')
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null)
  const [bundleFiles, setBundleFiles] = useState<BundleFile[]>([])
  const [diagnostics, setDiagnostics] = useState<Diagnostic[]>([])
  const [drawerOpen, setDrawerOpen] = useState(true)
  const [drawerTab, setDrawerTab] = useState<DrawerTab>('siroq')
  const [toast, setToast] = useState<string | null>(null)
  const [dirty, setDirty] = useState(false)
  const [measuredById, setMeasuredById] = useState<Record<string, { width?: number; height?: number }>>({})
  const [workspaceDir, setWorkspaceDir] = useState<string>('')
  const [siroqBinAvailable, setSiroqBinAvailable] = useState<boolean>(false)
  const [requestedAsset, setRequestedAsset] = useState<AssetOpenRequest | null>(null)
  const [runningTests, setRunningTests] = useState(false)
  const [testResult, setTestResult] = useState<SiroqTestResult | null>(null)

  // Open workspace modal state
  const [openModalVisible, setOpenModalVisible] = useState(false)
  const [openDirInput, setOpenDirInput] = useState('')
  const [openCreateDir, setOpenCreateDir] = useState(false)
  const [openingWorkspace, setOpeningWorkspace] = useState(false)

  const notify = useCallback((msg: string) => {
    setToast(msg)
    setTimeout(() => setToast((cur) => (cur === msg ? null : cur)), 3200)
  }, [])

  useEffect(() => {
    Promise.all([api.getCatalog(), api.getProject()])
      .then(([cat, projRes]) => {
        setCatalog(cat)
        setProject(projRes.project)
        setActiveRouteId(projRes.project.routes[0]?.id || '')
        setBundleFiles(projRes.files || [])
        setWorkspaceDir(projRes.workspaceDir || '')
        setSiroqBinAvailable(Boolean(projRes.siroqBinAvailable))
        setDiagnostics(projRes.validation?.diagnostics || [])
      })
      .catch((err) => notify(`Load error: ${err.message}`))
  }, [notify])

  // Debounced validation & Siroq bundle preview
  useEffect(() => {
    if (!project) return
    const timer = setTimeout(() => {
      api
        .previewSiroq(project)
        .then((res) => {
          setBundleFiles(res.files || [])
          setDiagnostics(res.validation?.diagnostics || [])
        })
        .catch(() => {})
    }, 300)
    return () => clearTimeout(timer)
  }, [project])

  const activeRoute = useMemo(
    () => project?.routes.find((r) => r.id === activeRouteId) || project?.routes[0],
    [project, activeRouteId],
  )

  const updateActiveRoute = useCallback(
    (updater: (r: RouteModel) => RouteModel) => {
      setProject((prev) => {
        if (!prev) return prev
        const targetId = activeRoute?.id
        return {
          ...prev,
          routes: prev.routes.map((r) => (r.id === targetId ? updater(r) : r)),
        }
      })
      setDirty(true)
    },
    [activeRoute?.id],
  )

  const handleRenameRoute = useCallback((oldId: string, newId: string) => {
    setProject((prev) => {
      if (!prev) return prev
      return {
        ...prev,
        routes: prev.routes.map((r) => (r.id === oldId ? { ...r, id: newId } : r)),
      }
    })
    setActiveRouteId((cur) => (cur === oldId ? newId : cur))
    setDirty(true)
  }, [])

  const handleDeleteRoute = useCallback(
    (routeId: string) => {
      setProject((prev) => {
        if (!prev || prev.routes.length <= 1) return prev
        const remaining = prev.routes.filter((r) => r.id !== routeId)
        if (activeRouteId === routeId) {
          setActiveRouteId(remaining[0]?.id || '')
        }
        return { ...prev, routes: remaining }
      })
      setSelectedNodeId(null)
      setDirty(true)
    },
    [activeRouteId],
  )

  const handleSave = useCallback(async (): Promise<boolean> => {
    if (!project) return false
    try {
      const res = await api.saveProject(project)
      setBundleFiles(res.files || [])
      setDiagnostics(res.validation.diagnostics || [])
      setDirty(false)
      notify(`Saved Siroq mediation to ${workspaceDir}`)
      return true
    } catch (err) {
      notify(`Save failed: ${err instanceof Error ? err.message : String(err)}`)
      return false
    }
  }, [project, workspaceDir, notify])

  // Global keyboard shortcuts (Cmd/Ctrl+S to save, Escape to close modal or deselect)
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        handleSave()
      } else if (e.key === 'Escape') {
        if (openModalVisible) {
          setOpenModalVisible(false)
        } else {
          setSelectedNodeId(null)
        }
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [handleSave, openModalVisible])

  const rfNodes: Node<StudioFlowNodeData>[] = useMemo(() => {
    if (!activeRoute) return []
    return activeRoute.nodes.map((n) => ({
      id: n.id,
      type: 'studioNode',
      position: n.position,
      measured: measuredById[n.id],
      selected: n.id === selectedNodeId,
      data: {
        model: n,
        diagnostics: diagnostics.filter((d) => d.routeId === activeRoute.id && d.nodeId === n.id),
      },
    }))
  }, [activeRoute, selectedNodeId, diagnostics, measuredById])

  const rfEdges: Edge[] = useMemo(() => {
    if (!activeRoute) return []
    return activeRoute.edges.map((e) => ({
      id: e.id,
      source: e.source,
      sourceHandle: e.sourceHandle || 'out',
      target: e.target,
      targetHandle: e.targetHandle || 'in',
      type: 'smoothstep',
    }))
  }, [activeRoute])

  const onNodesChange = useCallback(
    (changes: NodeChange[]) => {
      const dimChanges = changes.filter((c) => c.type === 'dimensions')
      if (dimChanges.length > 0) {
        setMeasuredById((prev) => {
          const next = { ...prev }
          for (const c of dimChanges) {
            if (c.type === 'dimensions' && c.dimensions) {
              next[c.id] = c.dimensions
            }
          }
          return next
        })
      }

      const modelChanges = changes.filter((c) => c.type !== 'dimensions' && c.type !== 'select')
      if (modelChanges.length === 0) return

      updateActiveRoute((r) => {
        const current: Node[] = r.nodes.map((n) => ({
          id: n.id,
          position: n.position,
          data: {},
        }))
        const next = applyNodeChanges(modelChanges, current)
        const nextIds = new Set(next.map((n) => n.id))
        const posById = new Map(next.map((n) => [n.id, n.position]))
        return {
          ...r,
          nodes: r.nodes
            .filter((n) => nextIds.has(n.id))
            .map((n) => ({ ...n, position: posById.get(n.id) || n.position })),
          edges: r.edges.filter((e) => nextIds.has(e.source) && nextIds.has(e.target)),
        }
      })
    },
    [updateActiveRoute],
  )

  const onEdgesChange = useCallback(
    (changes: EdgeChange[]) => {
      const modelChanges = changes.filter((c) => c.type !== 'select')
      if (modelChanges.length === 0) return
      updateActiveRoute((r) => {
        const current: Edge[] = r.edges.map((e) => ({
          id: e.id,
          source: e.source,
          sourceHandle: e.sourceHandle,
          target: e.target,
          targetHandle: e.targetHandle,
        }))
        const next = applyEdgeChanges(modelChanges, current)
        return {
          ...r,
          edges: next.map((e) => ({
            id: e.id,
            source: e.source,
            sourceHandle: e.sourceHandle || undefined,
            target: e.target,
            targetHandle: e.targetHandle || undefined,
          })),
        }
      })
    },
    [updateActiveRoute],
  )

  const onConnect = useCallback(
    (connection: Connection) => {
      updateActiveRoute((r) => {
        const current: Edge[] = r.edges.map((e) => ({
          id: e.id,
          source: e.source,
          sourceHandle: e.sourceHandle,
          target: e.target,
          targetHandle: e.targetHandle,
        }))
        const next = addEdge(connection, current)
        return {
          ...r,
          edges: next.map((e) => ({
            id: e.id,
            source: e.source,
            sourceHandle: e.sourceHandle || undefined,
            target: e.target,
            targetHandle: e.targetHandle || undefined,
          })),
        }
      })
    },
    [updateActiveRoute],
  )

  const handleAddEndpoint = useCallback(
    (role: 'from' | 'to', comp: ComponentSpec, pos?: Position) => {
      const id = `n-${Date.now().toString(36)}`
      const count = activeRoute?.nodes.length || 0
      const newNode: StudioNodeModel = {
        id,
        type: role === 'from' ? 'endpoint.from' : 'endpoint.to',
        component: comp.scheme,
        label: `${role === 'from' ? 'From' : 'To'} ${comp.name}`,
        position: pos || { x: 80 + count * 40, y: 140 + (count % 4) * 50 },
        config: { uri: comp.uriExample || `${comp.scheme}:endpoint` },
      }
      updateActiveRoute((r) => ({ ...r, nodes: [...r.nodes, newNode] }))
      setSelectedNodeId(id)
    },
    [activeRoute?.nodes.length, updateActiveRoute],
  )

  const handleAddEIP = useCallback(
    (eip: EIPSpec, pos?: Position) => {
      const id = `n-${Date.now().toString(36)}`
      const count = activeRoute?.nodes.length || 0
      const defaults: Record<string, unknown> = {}
      for (const f of eip.fields) {
        if (f.default !== undefined) defaults[f.key] = f.default
      }
      if (eip.type === 'eip.choice') {
        defaults.branches = [
          { id: 'when-0', label: 'Condition 1', expression: "${header.type == 'order'}" },
          { id: 'otherwise', label: 'Otherwise', otherwise: true },
        ]
      }
      const newNode: StudioNodeModel = {
        id,
        type: eip.type,
        label: eip.name,
        position: pos || { x: 160 + count * 40, y: 140 + (count % 4) * 50 },
        config: defaults,
      }
      updateActiveRoute((r) => ({ ...r, nodes: [...r.nodes, newNode] }))
      setSelectedNodeId(id)
    },
    [activeRoute?.nodes.length, updateActiveRoute],
  )

  const onCanvasDragOver = useCallback((e: DragEvent) => {
    if (e.dataTransfer.types.includes(PALETTE_DND_MIME)) {
      e.preventDefault()
      e.dataTransfer.dropEffect = 'move'
    }
  }, [])

  const onCanvasDrop = useCallback(
    (e: DragEvent) => {
      const raw = e.dataTransfer.getData(PALETTE_DND_MIME)
      if (!raw) return
      e.preventDefault()
      try {
        const payload = JSON.parse(raw) as PaletteDragPayload
        const pos = screenToFlowPosition({ x: e.clientX, y: e.clientY })
        const rounded = { x: Math.round(pos.x), y: Math.round(pos.y) }
        if (payload.kind === 'eip') {
          const eip = catalog.eips.find((item) => item.type === payload.type)
          if (eip) handleAddEIP(eip, rounded)
        } else if (payload.kind === 'endpoint') {
          const comp = catalog.components.find((c) => c.scheme === payload.scheme)
          if (comp) handleAddEndpoint(payload.role, comp, rounded)
        }
      } catch {
        // ignore invalid drag payload
      }
    },
    [catalog, handleAddEIP, handleAddEndpoint, screenToFlowPosition],
  )

  const handleAddRoute = () => {
    if (!project) return
    const idx = project.routes.length + 1
    const id = `route-${idx}`
    const newRoute: RouteModel = {
      id,
      description: 'New Siroq mediation route',
      sourceFile: 'routes/main.yaml',
      nodes: [
        {
          id: `from-${Date.now().toString(36)}`,
          type: 'endpoint.from',
          component: 'direct',
          label: `From direct:${id}`,
          position: { x: 80, y: 180 },
          config: { uri: `direct:${id}` },
        },
      ],
      edges: [],
    }
    setProject({ ...project, routes: [...project.routes, newRoute] })
    setActiveRouteId(id)
    setSelectedNodeId(null)
    setDirty(true)
  }

  const handleAutoLayout = () => {
    updateActiveRoute((r) => ({
      ...r,
      nodes: autoLayoutRoute(r.nodes, r.edges),
    }))
  }

  const handleExportBundle = async () => {
    if (!project) return
    try {
      const res = await api.exportSiroq(project)
      notify(`Written ${res.written.length} file(s), preserved ${res.preserved.length}`)
    } catch (err) {
      notify(`Export failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  const handleRunTests = async () => {
    if (dirty && project) {
      const saved = await handleSave()
      if (!saved) return
    }
    setRunningTests(true)
    setDrawerOpen(true)
    setDrawerTab('siroq')
    try {
      const res = await api.runSiroqTests()
      setTestResult(res)
      notify(res.passed ? `siroq test passed (${res.durationMs.toFixed(0)}ms)` : 'siroq test failed')
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      setTestResult({ passed: false, exitCode: -1, durationMs: 0, command: 'siroq test', output: '', error: msg })
      notify(`siroq test error: ${msg}`)
    } finally {
      setRunningTests(false)
    }
  }

  const handleOpenFolderModal = () => {
    setOpenDirInput(workspaceDir || '')
    setOpenCreateDir(false)
    setOpenModalVisible(true)
  }

  const handleConfirmOpenWorkspace = async () => {
    const dir = openDirInput.trim()
    if (!dir) return
    setOpeningWorkspace(true)
    try {
      const res = await api.openWorkspace(dir, openCreateDir)
      setProject(res.project)
      setActiveRouteId(res.project.routes[0]?.id || '')
      setSelectedNodeId(null)
      setMeasuredById({})
      setWorkspaceDir(res.workspaceDir || dir)
      setSiroqBinAvailable(Boolean(res.siroqBinAvailable))
      setBundleFiles(res.files || [])
      setDiagnostics(res.validation?.diagnostics || [])
      setTestResult(null)
      setDirty(false)
      setOpenModalVisible(false)
      notify(`Opened ${res.project.metadata.name} (${res.workspaceDir || dir})`)
    } catch (err) {
      notify(`Open failed: ${err instanceof Error ? err.message : String(err)}`)
    } finally {
      setOpeningWorkspace(false)
    }
  }

  const handleSelectDiagnostic = useCallback(
    (d: Diagnostic) => {
      if (d.routeId && project?.routes.some((r) => r.id === d.routeId)) {
        setActiveRouteId(d.routeId)
      }
      setSelectedNodeId(d.nodeId || null)
    },
    [project?.routes],
  )

  if (!project) {
    return (
      <div className="flex h-full items-center justify-center bg-slate-950 text-sm text-slate-400">
        Loading Siroq Studio...
      </div>
    )
  }

  const selectedNode = activeRoute?.nodes.find((n) => n.id === selectedNodeId)
  const errCount = diagnostics.filter((d) => d.severity === 'error').length
  const warnCount = diagnostics.filter((d) => d.severity === 'warning').length

  return (
    <div className="flex h-full flex-col bg-slate-950 text-slate-100">
      {/* Top toolbar */}
      <header className="flex h-12 shrink-0 items-center justify-between border-b border-slate-800 bg-slate-900 px-4">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex shrink-0 items-center gap-2 font-semibold tracking-tight text-slate-100">
            <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-yellow-500/20 text-yellow-400 ring-1 ring-yellow-500/40">
              <Workflow className="h-4 w-4" />
            </span>
            <span className="text-sm">Siroq Studio</span>
            <span className="rounded bg-yellow-500/15 px-1.5 py-0.5 font-mono text-[10px] font-medium text-yellow-300 ring-1 ring-yellow-500/30">
              siroq/v1 · GoCamel v1.4
            </span>
          </div>

          <button
            onClick={handleOpenFolderModal}
            title={workspaceDir ? `Workspace: ${workspaceDir}` : 'Open Siroq mediation folder'}
            className="inline-flex shrink-0 items-center gap-1.5 rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1 text-xs text-slate-300 hover:bg-slate-800"
          >
            <FolderOpen className="h-3.5 w-3.5 text-amber-400" />
            <span className="max-w-[160px] truncate font-mono">{project.metadata.name}</span>
          </button>

          <span className="text-slate-700">/</span>

          {/* Route tabs */}
          <div className="flex items-center gap-1 overflow-x-auto">
            {project.routes.map((r) => (
              <button
                key={r.id}
                onClick={() => {
                  setActiveRouteId(r.id)
                  setSelectedNodeId(null)
                }}
                className={[
                  'shrink-0 rounded-lg px-2.5 py-1 font-mono text-xs transition',
                  activeRoute?.id === r.id
                    ? 'bg-slate-800 text-sky-300 ring-1 ring-slate-700'
                    : 'text-slate-400 hover:bg-slate-800/60 hover:text-slate-200',
                ].join(' ')}
              >
                {r.id}
              </button>
            ))}
            <button
              onClick={handleAddRoute}
              title="Add Route"
              className="shrink-0 rounded-lg p-1 text-slate-400 hover:bg-slate-800 hover:text-slate-100"
            >
              <Plus className="h-4 w-4" />
            </button>
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          <button
            onClick={() => {
              setDrawerOpen(true)
              setDrawerTab('diagnostics')
            }}
            className={[
              'inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-xs font-medium transition',
              errCount > 0
                ? 'bg-rose-500/15 text-rose-300 hover:bg-rose-500/25'
                : warnCount > 0
                  ? 'bg-amber-500/15 text-amber-300 hover:bg-amber-500/25'
                  : 'bg-emerald-500/10 text-emerald-300 hover:bg-emerald-500/20',
            ].join(' ')}
          >
            {errCount > 0 || warnCount > 0 ? (
              <AlertTriangle className="h-3.5 w-3.5" />
            ) : (
              <CheckCircle2 className="h-3.5 w-3.5" />
            )}
            {errCount > 0
              ? `${errCount} error${errCount > 1 ? 's' : ''}${warnCount > 0 ? `, ${warnCount} warn` : ''}`
              : warnCount > 0
                ? `${warnCount} warning${warnCount > 1 ? 's' : ''}`
                : 'Valid'}
          </button>

          <button
            onClick={handleAutoLayout}
            title="Auto-layout canvas"
            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-xs text-slate-300 hover:bg-slate-800"
          >
            <LayoutGrid className="h-3.5 w-3.5" />
            Layout
          </button>

          <button
            onClick={handleSave}
            title="Save mediation bundle (Ctrl+S)"
            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-medium text-slate-100 hover:bg-slate-700"
          >
            <Save className="h-3.5 w-3.5" />
            {dirty ? 'Save*' : 'Save'}
          </button>

          <button
            onClick={handleRunTests}
            disabled={runningTests || !siroqBinAvailable}
            title="Run `siroq test` on current workspace (auto-saves changes)"
            className="inline-flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white transition hover:bg-emerald-500 disabled:opacity-40"
          >
            <Play className="h-3.5 w-3.5" />
            {runningTests ? 'Testing...' : 'Run siroq test'}
          </button>
        </div>
      </header>

      {/* Main 3-column workspace */}
      <div className="flex flex-1 overflow-hidden">
        <Palette catalog={catalog} onAddEndpoint={handleAddEndpoint} onAddEIP={handleAddEIP} />

        <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
          <div className="relative min-h-0 flex-1" onDragOver={onCanvasDragOver} onDrop={onCanvasDrop}>
            <div className="h-full w-full">
              <ReactFlow
                key={`${workspaceDir}:${activeRoute?.id || 'default'}`}
                nodes={rfNodes}
                edges={rfEdges}
                nodeTypes={nodeTypes}
                onNodesChange={onNodesChange}
                onEdgesChange={onEdgesChange}
                onConnect={onConnect}
                onNodeClick={(_, node) => setSelectedNodeId(node.id)}
                onPaneClick={() => setSelectedNodeId(null)}
                fitView
                proOptions={{ hideAttribution: true }}
              >
                <Background gap={20} size={1} color="#1e293b" />
                <Controls />
                <MiniMap nodeColor="#334155" maskColor="rgba(9, 13, 22, 0.75)" />
              </ReactFlow>
            </div>

            {toast && (
              <div className="pointer-events-none absolute right-4 top-4 rounded-lg border border-sky-500/40 bg-slate-900/95 px-3 py-2 text-xs text-sky-200 shadow-lg">
                {toast}
              </div>
            )}
          </div>

          <BottomDrawer
            open={drawerOpen}
            onToggleOpen={() => setDrawerOpen((v) => !v)}
            activeTab={drawerTab}
            onChangeTab={setDrawerTab}
            workspaceDir={workspaceDir}
            defaultRouteId={activeRoute?.id}
            siroqBinAvailable={siroqBinAvailable}
            requestedAsset={requestedAsset}
            onNotify={notify}
            bundleFiles={bundleFiles}
            onExportBundle={handleExportBundle}
            diagnostics={diagnostics}
            onSelectDiagnostic={handleSelectDiagnostic}
            runningTests={runningTests}
            testResult={testResult}
            onRunTests={handleRunTests}
          />
        </div>

        <Inspector
          catalog={catalog}
          project={project}
          route={activeRoute}
          selectedNode={selectedNode}
          onUpdateNode={(nodeId, updater) =>
            updateActiveRoute((r) => ({
              ...r,
              nodes: r.nodes.map((n) => (n.id === nodeId ? updater(n) : n)),
            }))
          }
          onDeleteNode={(nodeId) => {
            updateActiveRoute((r) => ({
              ...r,
              nodes: r.nodes.filter((n) => n.id !== nodeId),
              edges: r.edges.filter((e) => e.source !== nodeId && e.target !== nodeId),
            }))
            setSelectedNodeId(null)
          }}
          onUpdateRoute={updateActiveRoute}
          onRenameRoute={handleRenameRoute}
          onDeleteRoute={handleDeleteRoute}
          onUpdateProjectMeta={(updater) => {
            setProject((prev) => (prev ? { ...prev, metadata: updater(prev.metadata) } : prev))
            setDirty(true)
          }}
          onUpdateSiroqSpec={(updater) => {
            setProject((prev) => (prev ? { ...prev, siroq: updater(prev.siroq) } : prev))
            setDirty(true)
          }}
          onOpenScript={(scriptName) => {
            const clean = scriptName.replace(/\.js$/, '')
            setRequestedAsset({ path: `scripts/${clean}.js`, nonce: Date.now() })
            setDrawerOpen(true)
            setDrawerTab('siroq')
          }}
        />
      </div>

      {/* Open / Create Workspace Modal */}
      {openModalVisible && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/75 backdrop-blur-xs"
          onClick={() => setOpenModalVisible(false)}
        >
          <div
            className="w-full max-w-lg rounded-xl border border-slate-700 bg-slate-900 p-5 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2 text-sm font-semibold text-slate-100">
                <FolderOpen className="h-4 w-4 text-amber-400" />
                Open Siroq Mediation Directory
              </div>
              <button
                onClick={() => setOpenModalVisible(false)}
                className="rounded p-1 text-slate-400 hover:bg-slate-800 hover:text-slate-100"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <p className="mt-1.5 text-xs text-slate-400">
              Enter the path to an existing Siroq mediation bundle (containing <code className="text-slate-200">mediation.yaml</code>) or a new directory.
            </p>
            <form
              className="mt-4 space-y-3"
              onSubmit={(e) => {
                e.preventDefault()
                handleConfirmOpenWorkspace()
              }}
            >
              <div>
                <label className="mb-1 block text-xs text-slate-400">Directory Path</label>
                <input
                  autoFocus
                  value={openDirInput}
                  onChange={(e) => setOpenDirInput(e.target.value)}
                  placeholder="/path/to/my-mediation"
                  className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 font-mono text-xs text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <label className="flex items-center gap-2 text-xs text-slate-300">
                <input
                  type="checkbox"
                  checked={openCreateDir}
                  onChange={(e) => setOpenCreateDir(e.target.checked)}
                  className="rounded border-slate-700 bg-slate-950"
                />
                Create directory if it does not exist
              </label>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setOpenModalVisible(false)}
                  className="rounded-lg border border-slate-700 px-3 py-1.5 text-xs text-slate-300 hover:bg-slate-800"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={openingWorkspace || !openDirInput.trim()}
                  className="rounded-lg bg-sky-600 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-sky-500 disabled:opacity-40"
                >
                  {openingWorkspace ? 'Opening...' : 'Open Workspace'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  )
}
