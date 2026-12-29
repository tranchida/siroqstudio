import { useMemo, useState, type DragEvent } from 'react'
import { Plus, Search, Sparkles, PlayCircle, Send, Layers } from 'lucide-react'
import type { Catalog, ComponentSpec, EIPSpec } from '../types/studio'

export const PALETTE_DND_MIME = 'application/siroq-palette-item'

export type PaletteDragPayload =
  | { kind: 'endpoint'; role: 'from' | 'to'; scheme: string }
  | { kind: 'eip'; type: string }

interface PaletteProps {
  catalog: Catalog
  onAddEndpoint: (role: 'from' | 'to', comp: ComponentSpec) => void
  onAddEIP: (eip: EIPSpec) => void
}

export function Palette({ catalog, onAddEndpoint, onAddEIP }: PaletteProps) {
  const [query, setQuery] = useState('')
  const [tab, setTab] = useState<'all' | 'from' | 'to' | 'eip'>('all')

  const q = query.trim().toLowerCase()

  const sources = useMemo(
    () =>
      catalog.components.filter(
        (c) =>
          c.canConsume &&
          (!q || c.name.toLowerCase().includes(q) || c.scheme.toLowerCase().includes(q) || c.description.toLowerCase().includes(q)),
      ),
    [catalog.components, q],
  )

  const sinks = useMemo(
    () =>
      catalog.components.filter(
        (c) =>
          c.canProduce &&
          (!q || c.name.toLowerCase().includes(q) || c.scheme.toLowerCase().includes(q) || c.description.toLowerCase().includes(q)),
      ),
    [catalog.components, q],
  )

  const eips = useMemo(
    () =>
      catalog.eips.filter(
        (e) =>
          !q ||
          e.name.toLowerCase().includes(q) ||
          e.type.toLowerCase().includes(q) ||
          e.category.toLowerCase().includes(q) ||
          e.description.toLowerCase().includes(q),
      ),
    [catalog.eips, q],
  )

  const startDrag = (e: DragEvent, payload: PaletteDragPayload) => {
    e.dataTransfer.setData(PALETTE_DND_MIME, JSON.stringify(payload))
    e.dataTransfer.effectAllowed = 'move'
  }

  return (
    <aside className="flex w-64 shrink-0 flex-col border-r border-slate-800 bg-slate-900/80">
      <div className="border-b border-slate-800 p-3">
        <div className="flex items-center justify-between text-xs font-semibold uppercase tracking-wider text-slate-400">
          <span className="flex items-center gap-2">
            <Layers className="h-3.5 w-3.5 text-sky-400" />
            Palette
          </span>
          <span className="text-[10px] font-normal normal-case text-slate-500">Click or drag</span>
        </div>
        <div className="relative mt-2">
          <Search className="pointer-events-none absolute left-2.5 top-2 h-3.5 w-3.5 text-slate-500" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search components, EIPs..."
            className="w-full rounded-lg border border-slate-800 bg-slate-950 py-1.5 pl-8 pr-2.5 text-xs text-slate-100 placeholder:text-slate-500 focus:border-sky-500 focus:outline-none"
          />
        </div>
        <div className="mt-2 grid grid-cols-4 gap-1 text-[11px]">
          {(['all', 'from', 'to', 'eip'] as const).map((t) => (
            <button
              key={t}
              onClick={() => setTab(t)}
              className={[
                'rounded-md py-1 font-medium capitalize transition',
                tab === t
                  ? 'bg-sky-500/20 text-sky-300 ring-1 ring-sky-500/40'
                  : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200',
              ].join(' ')}
            >
              {t}
            </button>
          ))}
        </div>
      </div>

      <div className="flex-1 space-y-4 overflow-y-auto p-3">
        {(tab === 'all' || tab === 'eip') && eips.length > 0 && (
          <section>
            <div className="mb-1.5 flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wider text-amber-400/90">
              <Sparkles className="h-3 w-3" />
              EIPs ({eips.length})
            </div>
            <div className="space-y-1">
              {eips.map((eip) => (
                <button
                  key={eip.type}
                  draggable
                  onDragStart={(e) => startDrag(e, { kind: 'eip', type: eip.type })}
                  onClick={() => onAddEIP(eip)}
                  title={eip.description}
                  className="group flex w-full cursor-grab items-center justify-between rounded-lg border border-slate-800/80 bg-slate-950/60 px-2.5 py-1.5 text-left transition hover:border-sky-500/50 hover:bg-slate-800/70 active:cursor-grabbing"
                >
                  <div className="min-w-0">
                    <div className="truncate text-xs font-medium text-slate-200">{eip.name}</div>
                    <div className="truncate text-[10px] text-slate-500">{eip.category}</div>
                  </div>
                  <Plus className="h-3.5 w-3.5 shrink-0 text-slate-500 group-hover:text-sky-400" />
                </button>
              ))}
            </div>
          </section>
        )}

        {(tab === 'all' || tab === 'from') && sources.length > 0 && (
          <section>
            <div className="mb-1.5 flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wider text-emerald-400/90">
              <PlayCircle className="h-3 w-3" />
              Sources · From ({sources.length})
            </div>
            <div className="space-y-1">
              {sources.map((c) => (
                <button
                  key={`from-${c.scheme}`}
                  draggable
                  onDragStart={(e) => startDrag(e, { kind: 'endpoint', role: 'from', scheme: c.scheme })}
                  onClick={() => onAddEndpoint('from', c)}
                  title={c.description}
                  className="group flex w-full cursor-grab items-center justify-between rounded-lg border border-slate-800/80 bg-slate-950/60 px-2.5 py-1.5 text-left transition hover:border-emerald-500/50 hover:bg-slate-800/70 active:cursor-grabbing"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="truncate text-xs font-medium text-slate-200">{c.name}</span>
                      {!c.core && (
                        <span className="rounded bg-slate-800 px-1 text-[9px] text-slate-400">ext</span>
                      )}
                    </div>
                    <div className="truncate font-mono text-[10px] text-slate-500">{c.scheme}:</div>
                  </div>
                  <Plus className="h-3.5 w-3.5 shrink-0 text-slate-500 group-hover:text-emerald-400" />
                </button>
              ))}
            </div>
          </section>
        )}

        {(tab === 'all' || tab === 'to') && sinks.length > 0 && (
          <section>
            <div className="mb-1.5 flex items-center gap-1.5 text-[11px] font-semibold uppercase tracking-wider text-violet-400/90">
              <Send className="h-3 w-3" />
              Destinations · To ({sinks.length})
            </div>
            <div className="space-y-1">
              {sinks.map((c) => (
                <button
                  key={`to-${c.scheme}`}
                  draggable
                  onDragStart={(e) => startDrag(e, { kind: 'endpoint', role: 'to', scheme: c.scheme })}
                  onClick={() => onAddEndpoint('to', c)}
                  title={c.description}
                  className="group flex w-full cursor-grab items-center justify-between rounded-lg border border-slate-800/80 bg-slate-950/60 px-2.5 py-1.5 text-left transition hover:border-violet-500/50 hover:bg-slate-800/70 active:cursor-grabbing"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-1.5">
                      <span className="truncate text-xs font-medium text-slate-200">{c.name}</span>
                      {!c.core && (
                        <span className="rounded bg-slate-800 px-1 text-[9px] text-slate-400">ext</span>
                      )}
                    </div>
                    <div className="truncate font-mono text-[10px] text-slate-500">{c.scheme}:</div>
                  </div>
                  <Plus className="h-3.5 w-3.5 shrink-0 text-slate-500 group-hover:text-violet-400" />
                </button>
              ))}
            </div>
          </section>
        )}
      </div>
    </aside>
  )
}
