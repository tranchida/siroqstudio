import { useEffect, useState } from 'react'
import {
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronUp,
  Code2,
  Copy,
  Download,
  FileCode2,
  Play,
  Plus,
  Save,
  Trash2,
} from 'lucide-react'
import { api } from '../api/client'
import type {
  BundleAsset,
  BundleFile,
  Diagnostic,
  SiroqTestResult,
} from '../types/studio'

export type DrawerTab = 'siroq' | 'bundle' | 'diagnostics'

export interface AssetOpenRequest {
  path: string
  nonce: number
}

interface BottomDrawerProps {
  open: boolean
  onToggleOpen: () => void
  activeTab: DrawerTab
  onChangeTab: (tab: DrawerTab) => void
  workspaceDir: string
  defaultRouteId?: string
  siroqBinAvailable: boolean
  requestedAsset?: AssetOpenRequest | null
  onNotify: (msg: string) => void
  bundleFiles: BundleFile[]
  onExportBundle: () => Promise<void>
  diagnostics: Diagnostic[]
  onSelectDiagnostic?: (d: Diagnostic) => void
  runningTests: boolean
  testResult: SiroqTestResult | null
  onRunTests: () => Promise<void>
}

function assetBadge(kind: BundleAsset['kind']): { text: string; cls: string } {
  switch (kind) {
    case 'test':
      return { text: 'TEST', cls: 'bg-emerald-500/15 text-emerald-300' }
    case 'unit':
      return { text: 'UNIT', cls: 'bg-sky-500/15 text-sky-300' }
    case 'types':
      return { text: 'DTS', cls: 'bg-slate-700 text-slate-300' }
    default:
      return { text: 'JS', cls: 'bg-yellow-500/15 text-yellow-300' }
  }
}

export function BottomDrawer({
  open,
  onToggleOpen,
  activeTab,
  onChangeTab,
  workspaceDir,
  defaultRouteId,
  siroqBinAvailable,
  requestedAsset,
  onNotify,
  bundleFiles,
  onExportBundle,
  diagnostics,
  onSelectDiagnostic,
  runningTests,
  testResult,
  onRunTests,
}: BottomDrawerProps) {
  const [selectedFile, setSelectedFile] = useState<string>('routes/main.yaml')
  const [exporting, setExporting] = useState(false)

  // Siroq scripts/tests editor state
  const [assets, setAssets] = useState<BundleAsset[]>([])
  const [activeAssetPath, setActiveAssetPath] = useState<string>('')
  const [assetContent, setAssetContent] = useState<string>('')
  const [assetDirty, setAssetDirty] = useState(false)

  const refreshAssets = async () => {
    try {
      const res = await api.listSiroqAssets()
      setAssets(res.assets || [])
      return res.assets || []
    } catch {
      return []
    }
  }

  const openAsset = async (path: string, createIfMissing?: string) => {
    try {
      const a = await api.readSiroqAsset(path)
      setActiveAssetPath(a.path)
      setAssetContent(a.content || '')
      setAssetDirty(false)
    } catch {
      if (createIfMissing !== undefined) {
        setActiveAssetPath(path)
        setAssetContent(createIfMissing)
        setAssetDirty(true)
      }
    }
  }

  useEffect(() => {
    setActiveAssetPath('')
    setAssetContent('')
    setAssetDirty(false)
    refreshAssets().then((list) => {
      if (list.length > 0) {
        openAsset(list[0].path)
      }
    })
  }, [workspaceDir])

  useEffect(() => {
    if (activeTab === 'siroq' && open) {
      refreshAssets().then((list) => {
        if (requestedAsset?.path) {
          const name = requestedAsset.path.replace(/^scripts\//, '').replace(/\.js$/, '')
          openAsset(
            requestedAsset.path,
            `/// <reference path="./siroq.d.ts" />\n\n/**\n * @param {SiroqExchange} exchange\n */\nexport function process(exchange) {\n  // TODO: ${name}\n  exchange.setBody(exchange.body());\n}\n`,
          )
        } else if (!activeAssetPath && list.length > 0) {
          openAsset(list[0].path)
        }
      })
    }
  }, [activeTab, open, requestedAsset])

  const handleSaveAsset = async () => {
    if (!activeAssetPath) return
    try {
      await api.writeSiroqAsset(activeAssetPath, assetContent)
      setAssetDirty(false)
      await refreshAssets()
      onNotify(`Saved ${activeAssetPath}`)
    } catch (err) {
      onNotify(`Save failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  const handleDeleteAsset = async (path: string) => {
    if (!window.confirm(`Delete ${path} from disk?`)) return
    try {
      await api.deleteSiroqAsset(path)
      const list = await refreshAssets()
      if (activeAssetPath === path) {
        if (list.length > 0) {
          openAsset(list[0].path)
        } else {
          setActiveAssetPath('')
          setAssetContent('')
          setAssetDirty(false)
        }
      }
      onNotify(`Deleted ${path}`)
    } catch (err) {
      onNotify(`Delete failed: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  const handleNewScript = () => {
    const name = window.prompt('New JS script name (without .js):', 'transform')
    if (!name) return
    const clean = name.trim().replace(/^scripts\//, '').replace(/\.js$/, '')
    if (!clean) return
    const path = `scripts/${clean}.js`
    setActiveAssetPath(path)
    setAssetContent(
      `/// <reference path="./siroq.d.ts" />\n\n/**\n * @param {SiroqExchange} exchange\n */\nexport function process(exchange) {\n  const body = exchange.body();\n  exchange.setBody(body);\n}\n`,
    )
    setAssetDirty(true)
  }

  const handleNewTest = () => {
    const name = window.prompt('New Siroq test suite name (without .test.yaml):', 'main')
    if (!name) return
    const clean = name.trim().replace(/^tests\//, '').replace(/\.test\.ya?ml$/, '')
    if (!clean) return
    const path = `tests/${clean}.test.yaml`
    const routeID = defaultRouteId || 'main'
    setActiveAssetPath(path)
    setAssetContent(
      `# Offline integration tests executed with: siroq test .\nprops: {}\nsecrets: {}\nmocks: {}\n\ncases:\n  - name: "Happy path"\n    route: ${routeID}\n    input:\n      headers: {}\n      body: '{"sample":true}'\n    expect:\n      status: OK\n`,
    )
    setAssetDirty(true)
  }

  const handleExport = async () => {
    setExporting(true)
    try {
      await onExportBundle()
      await refreshAssets()
    } finally {
      setExporting(false)
    }
  }

  const handleRunTestsClick = async () => {
    if (assetDirty && activeAssetPath) {
      await handleSaveAsset()
    }
    await onRunTests()
  }

  const currentFile = bundleFiles.find((f) => f.path === selectedFile) || bundleFiles[0]
  const errCount = diagnostics.filter((d) => d.severity === 'error').length
  const warnCount = diagnostics.filter((d) => d.severity === 'warning').length

  const handleCopyYAML = async () => {
    if (!currentFile?.content) return
    try {
      await navigator.clipboard.writeText(currentFile.content)
      onNotify(`Copied ${currentFile.path} to clipboard`)
    } catch {
      onNotify('Failed to copy to clipboard')
    }
  }

  return (
    <div
      className={[
        'flex shrink-0 flex-col border-t border-slate-800 bg-slate-950 transition-all',
        open ? 'h-72' : 'h-10',
      ].join(' ')}
    >
      {/* Tab bar */}
      <div className="flex h-10 shrink-0 items-center justify-between border-b border-slate-800 bg-slate-900/90 px-3">
        <div className="flex items-center gap-1 text-xs">
          <TabButton
            active={activeTab === 'siroq'}
            onClick={() => {
              onChangeTab('siroq')
              if (!open) onToggleOpen()
            }}
            icon={<FileCode2 className="h-3.5 w-3.5 text-yellow-400" />}
            label={`Scripts & Tests (${assets.length})`}
          />
          <TabButton
            active={activeTab === 'bundle'}
            onClick={() => {
              onChangeTab('bundle')
              if (!open) onToggleOpen()
            }}
            icon={<Code2 className="h-3.5 w-3.5 text-sky-400" />}
            label={`Bundle YAML (${bundleFiles.length})`}
          />
          <TabButton
            active={activeTab === 'diagnostics'}
            onClick={() => {
              onChangeTab('diagnostics')
              if (!open) onToggleOpen()
            }}
            icon={
              <AlertTriangle
                className={`h-3.5 w-3.5 ${errCount > 0 ? 'text-rose-400' : warnCount > 0 ? 'text-amber-400' : 'text-slate-400'}`}
              />
            }
            label={`Diagnostics (${diagnostics.length})`}
          />
        </div>

        <button
          onClick={onToggleOpen}
          className="rounded p-1 text-slate-400 hover:bg-slate-800 hover:text-slate-100"
          title={open ? 'Collapse panel' : 'Expand panel'}
        >
          {open ? <ChevronDown className="h-4 w-4" /> : <ChevronUp className="h-4 w-4" />}
        </button>
      </div>

      {open && (
        <div className="flex-1 overflow-hidden">
          {activeTab === 'siroq' && (
            <div className="grid h-full grid-cols-12 divide-x divide-slate-800 text-xs">
              {/* Asset list */}
              <div className="col-span-3 flex flex-col overflow-hidden">
                <div className="flex items-center justify-between border-b border-slate-800 px-3 py-1.5 text-[10px] font-semibold uppercase tracking-wider text-slate-400">
                  <span>scripts/ &amp; tests/</span>
                  <div className="flex items-center gap-1">
                    <button
                      onClick={handleNewScript}
                      title="New JS script"
                      className="inline-flex items-center gap-0.5 rounded bg-yellow-500/15 px-1.5 py-0.5 text-[10px] text-yellow-300 hover:bg-yellow-500/25"
                    >
                      <Plus className="h-3 w-3" /> JS
                    </button>
                    <button
                      onClick={handleNewTest}
                      title="New test suite"
                      className="inline-flex items-center gap-0.5 rounded bg-emerald-500/15 px-1.5 py-0.5 text-[10px] text-emerald-300 hover:bg-emerald-500/25"
                    >
                      <Plus className="h-3 w-3" /> Test
                    </button>
                  </div>
                </div>
                <div className="flex-1 space-y-1 overflow-y-auto p-2">
                  {assets.length === 0 ? (
                    <div className="p-2 text-[11px] text-slate-500">
                      No files in scripts/ or tests/. Click <strong>+ JS</strong>, <strong>+ Test</strong>, or{' '}
                      <strong>Scaffold Missing Files</strong>.
                    </div>
                  ) : (
                    assets.map((a) => {
                      const badge = assetBadge(a.kind)
                      return (
                        <div
                          key={a.path}
                          className={[
                            'group flex w-full items-center justify-between gap-1 rounded-lg px-2 py-1.5 font-mono text-[11px] transition',
                            activeAssetPath === a.path
                              ? 'bg-yellow-500/15 text-yellow-200 ring-1 ring-yellow-500/40'
                              : 'bg-slate-900/60 text-slate-300 hover:bg-slate-800',
                          ].join(' ')}
                        >
                          <button
                            onClick={() => openAsset(a.path)}
                            className="flex min-w-0 flex-1 items-center gap-1.5 text-left"
                          >
                            <span className={`shrink-0 rounded px-1 py-0.2 text-[9px] font-semibold ${badge.cls}`}>
                              {badge.text}
                            </span>
                            <span className="truncate">{a.path}</span>
                          </button>
                          <button
                            onClick={() => handleDeleteAsset(a.path)}
                            title={`Delete ${a.path}`}
                            className="shrink-0 rounded p-0.5 text-slate-500 opacity-0 transition hover:text-rose-400 group-hover:opacity-100"
                          >
                            <Trash2 className="h-3 w-3" />
                          </button>
                        </div>
                      )
                    })
                  )}
                </div>
              </div>

              {/* Editor */}
              <div className="col-span-5 flex flex-col overflow-hidden">
                <div className="flex items-center justify-between border-b border-slate-800 bg-slate-900/50 px-3 py-1.5">
                  <span className="truncate font-mono text-[11px] text-slate-300">
                    {activeAssetPath || 'Select or create a file'}
                    {assetDirty ? ' *' : ''}
                  </span>
                  <button
                    onClick={handleSaveAsset}
                    disabled={!activeAssetPath}
                    className="inline-flex items-center gap-1 rounded bg-sky-600 px-2.5 py-1 text-[11px] font-medium text-white hover:bg-sky-500 disabled:opacity-40"
                  >
                    <Save className="h-3 w-3" /> Save File
                  </button>
                </div>
                <textarea
                  value={assetContent}
                  onChange={(e) => {
                    setAssetContent(e.target.value)
                    setAssetDirty(true)
                  }}
                  onKeyDown={(e) => {
                    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
                      e.preventDefault()
                      e.stopPropagation()
                      handleSaveAsset()
                    }
                  }}
                  spellCheck={false}
                  placeholder="// Select a file from scripts/ or tests/ to edit..."
                  className="flex-1 resize-none bg-slate-950 p-3 font-mono text-xs leading-relaxed text-slate-100 focus:outline-none"
                />
              </div>

              {/* siroq test runner */}
              <div className="col-span-4 flex flex-col overflow-hidden">
                <div className="flex items-center justify-between border-b border-slate-800 bg-slate-900/50 px-3 py-1.5">
                  <span className="text-[10px] font-semibold uppercase tracking-wider text-slate-400">
                    Offline Integration Tests
                  </span>
                  <button
                    onClick={handleRunTestsClick}
                    disabled={runningTests || !siroqBinAvailable}
                    className="inline-flex items-center gap-1 rounded bg-emerald-600 px-2.5 py-1 text-[11px] font-medium text-white hover:bg-emerald-500 disabled:opacity-40"
                  >
                    <Play className="h-3 w-3" />
                    {runningTests ? 'Running...' : 'Run siroq test'}
                  </button>
                </div>
                <div className="flex-1 overflow-auto p-3 font-mono text-[11px]">
                  {!siroqBinAvailable && (
                    <div className="rounded border border-amber-500/30 bg-amber-500/10 p-2 text-amber-300">
                      siroq binary not found in PATH or ../siroq/bin/siroq (set SIROQ_BIN).
                    </div>
                  )}
                  {testResult ? (
                    <div className="space-y-2">
                      <div className="flex items-center justify-between">
                        <span
                          className={
                            testResult.passed
                              ? 'font-semibold text-emerald-400'
                              : 'font-semibold text-rose-400'
                          }
                        >
                          {testResult.passed ? 'PASS' : `FAIL (exit ${testResult.exitCode})`}
                        </span>
                        <span className="text-[10px] text-slate-500">
                          {testResult.durationMs.toFixed(0)} ms
                        </span>
                      </div>
                      <pre className="whitespace-pre-wrap text-[11px] text-slate-200">
                        {testResult.output || testResult.error}
                      </pre>
                    </div>
                  ) : (
                    <div className="text-slate-500">
                      Click <strong>Run siroq test</strong> to execute tests/*.test.yaml offline against the current workspace.
                    </div>
                  )}
                </div>
              </div>
            </div>
          )}

          {activeTab === 'bundle' && (
            <div className="flex h-full flex-col">
              <div className="flex items-center justify-between gap-2 border-b border-slate-800 bg-slate-900/50 px-3 py-1.5">
                <div className="flex items-center gap-1 overflow-x-auto">
                  {bundleFiles.map((f) => (
                    <button
                      key={f.path}
                      onClick={() => setSelectedFile(f.path)}
                      className={[
                        'shrink-0 rounded px-2.5 py-1 font-mono text-[11px] transition',
                        currentFile?.path === f.path
                          ? 'bg-sky-500/20 text-sky-300'
                          : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200',
                      ].join(' ')}
                    >
                      {f.path}
                      {f.preserveIfExists ? ' (safe)' : ''}
                    </button>
                  ))}
                </div>
                <div className="flex shrink-0 items-center gap-1.5">
                  <button
                    onClick={handleCopyYAML}
                    disabled={!currentFile?.content}
                    className="inline-flex items-center gap-1 rounded-lg border border-slate-700 bg-slate-800 px-2.5 py-1 text-xs font-medium text-slate-200 hover:bg-slate-700 disabled:opacity-40"
                  >
                    <Copy className="h-3.5 w-3.5" />
                    Copy
                  </button>
                  <button
                    onClick={handleExport}
                    disabled={exporting}
                    className="inline-flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
                  >
                    <Download className="h-3.5 w-3.5" />
                    {exporting ? 'Writing...' : 'Scaffold Missing Files'}
                  </button>
                </div>
              </div>
              <pre className="flex-1 overflow-auto p-3 font-mono text-xs leading-relaxed text-sky-100">
                {currentFile?.content || '# No bundle files'}
              </pre>
            </div>
          )}

          {activeTab === 'diagnostics' && (
            <div className="h-full space-y-1.5 overflow-y-auto p-3 text-xs">
              {diagnostics.length === 0 ? (
                <div className="flex items-center gap-2 text-emerald-400">
                  <CheckCircle2 className="h-4 w-4" />
                  All routes and Siroq manifest settings are valid.
                </div>
              ) : (
                diagnostics.map((d, idx) => (
                  <button
                    key={idx}
                    type="button"
                    onClick={() => onSelectDiagnostic?.(d)}
                    className={[
                      'flex w-full items-center gap-2 rounded-lg border px-3 py-2 text-left transition',
                      d.severity === 'error'
                        ? 'border-rose-500/40 bg-rose-500/10 text-rose-200 hover:bg-rose-500/20'
                        : 'border-amber-500/40 bg-amber-500/10 text-amber-200 hover:bg-amber-500/20',
                    ].join(' ')}
                  >
                    <AlertTriangle className="h-3.5 w-3.5 shrink-0" />
                    <span className="font-mono text-[11px] opacity-80">
                      [{d.routeId || 'mediation'}
                      {d.nodeId ? `/${d.nodeId}` : ''}]
                    </span>
                    <span className="flex-1">{d.message}</span>
                    {(d.routeId || d.nodeId) && (
                      <span className="text-[10px] opacity-60">Inspect →</span>
                    )}
                  </button>
                ))
              )}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function TabButton({
  active,
  onClick,
  icon,
  label,
}: {
  active: boolean
  onClick: () => void
  icon: React.ReactNode
  label: string
}) {
  return (
    <button
      onClick={onClick}
      className={[
        'inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 font-medium transition',
        active ? 'bg-slate-800 text-slate-100' : 'text-slate-400 hover:bg-slate-800/50 hover:text-slate-200',
      ].join(' ')}
    >
      {icon}
      {label}
    </button>
  )
}
