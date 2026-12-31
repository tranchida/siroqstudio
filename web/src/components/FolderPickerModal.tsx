import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  ArrowUp,
  CheckCircle2,
  ChevronRight,
  Eye,
  EyeOff,
  Folder,
  FolderOpen,
  FolderPlus,
  Home,
  Search,
  Workflow,
  X,
} from 'lucide-react'
import { api } from '../api/client'
import type { BrowseResponse } from '../types/studio'

interface FolderPickerModalProps {
  open: boolean
  initialDir: string
  onClose: () => void
  onSelectDir: (dir: string, create?: boolean) => Promise<void>
}

interface Crumb {
  label: string
  path: string
}

function buildBreadcrumbs(dir: string): Crumb[] {
  if (!dir) return []
  const isAbs = dir.startsWith('/')
  const parts = dir.split('/').filter(Boolean)
  const crumbs: Crumb[] = []
  if (isAbs) {
    crumbs.push({ label: '/', path: '/' })
  }
  let acc = isAbs ? '' : ''
  for (const part of parts) {
    acc = acc ? `${acc}/${part}` : isAbs ? `/${part}` : part
    crumbs.push({ label: part, path: acc })
  }
  return crumbs
}

export function FolderPickerModal({ open, initialDir, onClose, onSelectDir }: FolderPickerModalProps) {
  const [browse, setBrowse] = useState<BrowseResponse | null>(null)
  const [pathInput, setPathInput] = useState(initialDir)
  const [filter, setFilter] = useState('')
  const [showHidden, setShowHidden] = useState(false)
  const [loading, setLoading] = useState(false)
  const [opening, setOpening] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Inline new-folder state
  const [creatingFolder, setCreatingFolder] = useState(false)
  const [newFolderName, setNewFolderName] = useState('')

  const loadDir = useCallback(async (dir: string, hidden: boolean) => {
    setLoading(true)
    setError(null)
    try {
      const res = await api.browseWorkspace(dir, hidden)
      setBrowse(res)
      setPathInput(res.dir)
      setFilter('')
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!open) return
    setCreatingFolder(false)
    setNewFolderName('')
    setError(null)
    // Start in parent directory if current dir is not a Siroq bundle? Actually starting in current workspace dir is clearest.
    loadDir(initialDir, showHidden)
  }, [open, initialDir, loadDir, showHidden])

  const filteredEntries = useMemo(() => {
    if (!browse) return []
    const q = filter.trim().toLowerCase()
    if (!q) return browse.entries
    return browse.entries.filter((e) => e.name.toLowerCase().includes(q))
  }, [browse, filter])

  const crumbs = useMemo(() => buildBreadcrumbs(browse?.dir || ''), [browse?.dir])

  if (!open) return null

  const handleOpenPath = async (dir: string, create = false) => {
    setOpening(true)
    setError(null)
    try {
      await onSelectDir(dir, create)
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setOpening(false)
    }
  }

  const handleCreateAndOpen = async () => {
    const clean = newFolderName.trim().replace(/^\/+|\/+$/g, '')
    if (!clean || !browse) return
    const target = `${browse.dir.replace(/\/+$/, '')}/${clean}`
    await handleOpenPath(target, true)
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/80 p-4 backdrop-blur-xs"
      onClick={onClose}
    >
      <div
        className="flex max-h-[82vh] w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-slate-700 bg-slate-900 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b border-slate-800 px-5 py-3.5">
          <div className="flex items-center gap-2 text-sm font-semibold text-slate-100">
            <FolderOpen className="h-4 w-4 text-amber-400" />
            Ouvrir un projet Siroq
          </div>
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg p-1 text-slate-400 hover:bg-slate-800 hover:text-slate-100"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Direct path bar + quick actions */}
        <div className="space-y-2.5 border-b border-slate-800 bg-slate-950/50 px-5 py-3">
          <form
            className="flex items-center gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              if (pathInput.trim()) loadDir(pathInput.trim(), showHidden)
            }}
          >
            <input
              value={pathInput}
              onChange={(e) => setPathInput(e.target.value)}
              placeholder="/chemin/vers/mediation ou ~/dev"
              className="flex-1 rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 font-mono text-xs text-slate-100 placeholder:text-slate-500 focus:border-sky-500 focus:outline-none"
            />
            <button
              type="submit"
              disabled={loading}
              className="rounded-lg border border-slate-700 bg-slate-800 px-3 py-1.5 text-xs font-medium text-slate-200 hover:bg-slate-700 disabled:opacity-40"
            >
              Aller
            </button>
          </form>

          {/* Navigation toolbar + breadcrumbs */}
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex min-w-0 flex-1 items-center gap-1 overflow-x-auto text-xs">
              <button
                type="button"
                onClick={() => browse?.home && loadDir(browse.home, showHidden)}
                disabled={!browse?.home || loading}
                title="Dossier personnel (~)"
                className="inline-flex shrink-0 items-center gap-1 rounded-md border border-slate-800 bg-slate-900 px-2 py-1 text-slate-300 hover:bg-slate-800 disabled:opacity-40"
              >
                <Home className="h-3.5 w-3.5 text-sky-400" />
              </button>
              <button
                type="button"
                onClick={() => browse?.parent && loadDir(browse.parent, showHidden)}
                disabled={!browse?.parent || loading}
                title="Dossier parent"
                className="inline-flex shrink-0 items-center gap-1 rounded-md border border-slate-800 bg-slate-900 px-2 py-1 text-slate-300 hover:bg-slate-800 disabled:opacity-40"
              >
                <ArrowUp className="h-3.5 w-3.5" />
              </button>

              <div className="ml-1 flex items-center gap-0.5 overflow-x-auto font-mono text-[11px]">
                {crumbs.map((c, i) => (
                  <span key={c.path} className="inline-flex shrink-0 items-center">
                    {i > 0 && <ChevronRight className="h-3 w-3 text-slate-600" />}
                    <button
                      type="button"
                      onClick={() => loadDir(c.path, showHidden)}
                      className={[
                        'rounded px-1.5 py-0.5 transition',
                        i === crumbs.length - 1
                          ? 'bg-slate-800 font-semibold text-sky-300'
                          : 'text-slate-400 hover:bg-slate-800/60 hover:text-slate-200',
                      ].join(' ')}
                    >
                      {c.label}
                    </button>
                  </span>
                ))}
              </div>
            </div>

            <div className="flex shrink-0 items-center gap-1.5">
              <button
                type="button"
                onClick={() => setShowHidden((v) => !v)}
                title={showHidden ? 'Masquer les dossiers cachés' : 'Afficher les dossiers cachés'}
                className="inline-flex items-center gap-1 rounded-md border border-slate-800 bg-slate-900 px-2 py-1 text-[11px] text-slate-400 hover:bg-slate-800 hover:text-slate-200"
              >
                {showHidden ? <Eye className="h-3.5 w-3.5 text-sky-400" /> : <EyeOff className="h-3.5 w-3.5" />}
              </button>
              <button
                type="button"
                onClick={() => {
                  setCreatingFolder((v) => !v)
                  setNewFolderName('')
                }}
                className="inline-flex items-center gap-1 rounded-md border border-slate-800 bg-slate-900 px-2.5 py-1 text-[11px] text-slate-300 hover:bg-slate-800"
              >
                <FolderPlus className="h-3.5 w-3.5 text-emerald-400" />
                Nouveau dossier
              </button>
            </div>
          </div>

          {creatingFolder && (
            <form
              className="flex items-center gap-2 rounded-lg border border-emerald-500/30 bg-emerald-500/5 p-2"
              onSubmit={(e) => {
                e.preventDefault()
                handleCreateAndOpen()
              }}
            >
              <input
                autoFocus
                value={newFolderName}
                onChange={(e) => setNewFolderName(e.target.value)}
                placeholder="nom-de-la-mediation"
                className="flex-1 rounded border border-slate-700 bg-slate-950 px-2.5 py-1 font-mono text-xs text-slate-100 focus:border-emerald-500 focus:outline-none"
              />
              <button
                type="submit"
                disabled={opening || !newFolderName.trim()}
                className="rounded bg-emerald-600 px-3 py-1 text-xs font-medium text-white hover:bg-emerald-500 disabled:opacity-40"
              >
                Créer et ouvrir
              </button>
            </form>
          )}

          {/* Filter */}
          <div className="relative">
            <Search className="pointer-events-none absolute left-2.5 top-2 h-3.5 w-3.5 text-slate-500" />
            <input
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              placeholder="Filtrer les sous-dossiers..."
              className="w-full rounded-lg border border-slate-800 bg-slate-950 py-1.5 pl-8 pr-3 text-xs text-slate-100 placeholder:text-slate-500 focus:border-sky-500 focus:outline-none"
            />
          </div>
        </div>

        {/* Error banner */}
        {error && (
          <div className="border-b border-rose-500/30 bg-rose-500/10 px-5 py-2 text-xs text-rose-300">{error}</div>
        )}

        {/* Directory list */}
        <div className="min-h-[240px] flex-1 overflow-y-auto p-3">
          {loading ? (
            <div className="flex h-48 items-center justify-center text-xs text-slate-500">Chargement...</div>
          ) : filteredEntries.length === 0 ? (
            <div className="flex h-48 flex-col items-center justify-center gap-1 text-xs text-slate-500">
              <span>Aucun sous-dossier ici.</span>
              {browse?.isSiroq && (
                <span className="text-emerald-400">Ce dossier est un bundle Siroq — cliquez sur « Ouvrir ce dossier ».</span>
              )}
            </div>
          ) : (
            <div className="space-y-1">
              {filteredEntries.map((entry) => (
                <div
                  key={entry.path}
                  className={[
                    'group flex items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs transition',
                    entry.isSiroq
                      ? 'border-yellow-500/30 bg-yellow-500/5 hover:border-yellow-500/60 hover:bg-yellow-500/10'
                      : 'border-transparent bg-slate-950/40 hover:border-slate-800 hover:bg-slate-800/60',
                  ].join(' ')}
                >
                  <button
                    type="button"
                    onClick={() => (entry.isSiroq ? handleOpenPath(entry.path) : loadDir(entry.path, showHidden))}
                    className="flex min-w-0 flex-1 items-center gap-2.5 text-left"
                  >
                    {entry.isSiroq ? (
                      <Workflow className="h-4 w-4 shrink-0 text-yellow-400" />
                    ) : (
                      <Folder className="h-4 w-4 shrink-0 text-amber-400/80" />
                    )}
                    <span className="truncate font-mono text-slate-100">{entry.name}</span>
                    {entry.isSiroq && (
                      <span className="shrink-0 rounded bg-yellow-500/20 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-yellow-300 ring-1 ring-yellow-500/30">
                        siroq/v1
                      </span>
                    )}
                  </button>

                  <div className="flex shrink-0 items-center gap-1.5">
                    {entry.isSiroq ? (
                      <>
                        <button
                          type="button"
                          onClick={() => loadDir(entry.path, showHidden)}
                          className="rounded px-2 py-1 text-[11px] text-slate-400 hover:bg-slate-800 hover:text-slate-200"
                        >
                          Explorer
                        </button>
                        <button
                          type="button"
                          disabled={opening}
                          onClick={() => handleOpenPath(entry.path)}
                          className="rounded bg-yellow-500/20 px-2.5 py-1 text-[11px] font-semibold text-yellow-200 hover:bg-yellow-500/30"
                        >
                          Ouvrir
                        </button>
                      </>
                    ) : (
                      <button
                        type="button"
                        onClick={() => loadDir(entry.path, showHidden)}
                        className="rounded p-1 text-slate-500 group-hover:text-slate-200"
                        title="Entrer dans ce dossier"
                      >
                        <ChevronRight className="h-4 w-4" />
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="flex items-center justify-between gap-3 border-t border-slate-800 bg-slate-950/70 px-5 py-3">
          <div className="flex min-w-0 items-center gap-2 text-xs">
            {browse?.isSiroq ? (
              <span className="inline-flex shrink-0 items-center gap-1 rounded bg-emerald-500/15 px-2 py-0.5 text-[11px] font-medium text-emerald-300">
                <CheckCircle2 className="h-3.5 w-3.5" />
                Bundle Siroq détecté
              </span>
            ) : (
              <span className="shrink-0 text-[11px] text-slate-500">Dossier courant :</span>
            )}
            <span className="truncate font-mono text-[11px] text-slate-300" title={browse?.dir}>
              {browse?.dir || pathInput}
            </span>
          </div>

          <div className="flex shrink-0 items-center gap-2">
            <button
              type="button"
              onClick={onClose}
              className="rounded-lg border border-slate-700 px-3 py-1.5 text-xs text-slate-300 hover:bg-slate-800"
            >
              Annuler
            </button>
            <button
              type="button"
              disabled={opening || !browse?.dir}
              onClick={() => browse?.dir && handleOpenPath(browse.dir)}
              className="rounded-lg bg-sky-600 px-3.5 py-1.5 text-xs font-semibold text-white hover:bg-sky-500 disabled:opacity-40"
            >
              {opening ? 'Ouverture...' : 'Ouvrir ce dossier'}
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
