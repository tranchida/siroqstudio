import { Plus, Settings2, Trash2 } from 'lucide-react'
import type {
  Catalog,
  ChoiceBranch,
  FieldSchema,
  MediationProject,
  RouteModel,
  SiroqSpec,
  StudioNodeModel,
} from '../types/studio'

interface InspectorProps {
  catalog: Catalog
  project: MediationProject
  route: RouteModel | undefined
  selectedNode: StudioNodeModel | undefined
  onUpdateNode: (nodeId: string, updater: (n: StudioNodeModel) => StudioNodeModel) => void
  onDeleteNode: (nodeId: string) => void
  onUpdateRoute: (updater: (r: RouteModel) => RouteModel) => void
  onRenameRoute: (oldId: string, newId: string) => void
  onDeleteRoute: (routeId: string) => void
  onUpdateProjectMeta: (updater: (m: MediationProject['metadata']) => MediationProject['metadata']) => void
  onUpdateSiroqSpec: (updater: (s: SiroqSpec) => SiroqSpec) => void
  onOpenScript?: (scriptName: string) => void
}

const SIMPLE_SNIPPETS = ['${body}', '${header.type}', '{{prop:key}}', '{{secret:key}}']

const POLLING_SCHEMES = new Set([
  'timer',
  'cron',
  'file',
  'ftp',
  'ftps',
  'sftp',
  'smb',
  'mail',
  'imap',
  'imaps',
  'pop3',
  'pop3s',
  'sql',
])

function detectAutoSingletonSchemes(project: MediationProject): string[] {
  const found = new Set<string>()
  for (const r of project.routes) {
    for (const n of r.nodes) {
      if (n.type !== 'endpoint.from') continue
      const uri = String(n.config?.uri || '').trim().toLowerCase()
      const idx = uri.indexOf(':')
      if (idx > 0) {
        const scheme = uri.slice(0, idx)
        if (POLLING_SCHEMES.has(scheme)) {
          found.add(scheme)
        }
      }
    }
  }
  return Array.from(found).sort()
}

export function Inspector({
  catalog,
  project,
  route,
  selectedNode,
  onUpdateNode,
  onDeleteNode,
  onUpdateRoute,
  onRenameRoute,
  onDeleteRoute,
  onUpdateProjectMeta,
  onUpdateSiroqSpec,
  onOpenScript,
}: InspectorProps) {
  if (!selectedNode) {
    const autoSingletonSchemes = detectAutoSingletonSchemes(project)

    return (
      <aside className="flex w-80 shrink-0 flex-col border-l border-slate-800 bg-slate-900/80">
        <div className="flex items-center gap-2 border-b border-slate-800 px-4 py-3 text-xs font-semibold uppercase tracking-wider text-slate-400">
          <Settings2 className="h-3.5 w-3.5 text-sky-400" />
          Route &amp; Siroq Manifest
        </div>
        <div className="flex-1 space-y-5 overflow-y-auto p-4 text-xs">
          {route && (
            <section className="space-y-3">
              <div className="flex items-center justify-between">
                <div className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">Active Route</div>
                {project.routes.length > 1 && (
                  <button
                    type="button"
                    onClick={() => {
                      if (window.confirm(`Delete route "${route.id}"?`)) {
                        onDeleteRoute(route.id)
                      }
                    }}
                    title="Delete route"
                    className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[10px] text-slate-400 hover:bg-rose-500/15 hover:text-rose-400"
                  >
                    <Trash2 className="h-3 w-3" /> Delete
                  </button>
                )}
              </div>
              <div>
                <label className="mb-1 block text-slate-400">Route ID</label>
                <input
                  value={route.id}
                  onChange={(e) => onRenameRoute(route.id, e.target.value)}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-slate-400">Route File</label>
                <input
                  value={route.sourceFile || 'routes/main.yaml'}
                  onChange={(e) => onUpdateRoute((r) => ({ ...r, sourceFile: e.target.value }))}
                  placeholder="routes/main.yaml"
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-[11px] text-slate-300 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-slate-400">Description</label>
                <textarea
                  rows={2}
                  value={route.description || ''}
                  onChange={(e) => onUpdateRoute((r) => ({ ...r, description: e.target.value }))}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-slate-400">Error Handler</label>
                <select
                  value={route.errorHandler?.type || 'none'}
                  onChange={(e) => {
                    const type = e.target.value as 'none' | 'deadLetterChannel'
                    onUpdateRoute((r) => ({
                      ...r,
                      errorHandler:
                        type === 'none'
                          ? undefined
                          : {
                              type: 'deadLetterChannel',
                              deadLetterUri:
                                r.errorHandler?.deadLetterUri ||
                                `nats-js:siroq.dlq.${project.metadata.name}.${r.id}?stream=SIROQ_DLQ`,
                              maxRedeliveries: r.errorHandler?.maxRedeliveries ?? 3,
                              redeliveryDelay: r.errorHandler?.redeliveryDelay || '500ms',
                              backOffMultiplier: r.errorHandler?.backOffMultiplier ?? 2,
                              handled: r.errorHandler?.handled ?? true,
                            },
                    }))
                  }}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-slate-100 focus:border-sky-500 focus:outline-none"
                >
                  <option value="none">Default (None)</option>
                  <option value="deadLetterChannel">Dead Letter Channel</option>
                </select>
              </div>
              {route.errorHandler?.type === 'deadLetterChannel' && (
                <div className="space-y-2 rounded-lg border border-slate-800 bg-slate-950/60 p-2.5">
                  <div>
                    <label className="mb-1 block text-slate-400">Dead Letter URI</label>
                    <input
                      value={route.errorHandler.deadLetterUri || ''}
                      onChange={(e) =>
                        onUpdateRoute((r) => ({
                          ...r,
                          errorHandler: { ...r.errorHandler!, deadLetterUri: e.target.value },
                        }))
                      }
                      className="w-full rounded border border-slate-800 bg-slate-950 px-2 py-1 font-mono text-slate-100"
                    />
                  </div>
                  <div className="grid grid-cols-3 gap-2">
                    <div>
                      <label className="mb-1 block text-slate-400">Retries</label>
                      <input
                        type="number"
                        min={0}
                        value={route.errorHandler.maxRedeliveries ?? 3}
                        onChange={(e) =>
                          onUpdateRoute((r) => ({
                            ...r,
                            errorHandler: { ...r.errorHandler!, maxRedeliveries: Number(e.target.value) },
                          }))
                        }
                        className="w-full rounded border border-slate-800 bg-slate-950 px-2 py-1 font-mono text-slate-100"
                      />
                    </div>
                    <div>
                      <label className="mb-1 block text-slate-400">Delay</label>
                      <input
                        value={route.errorHandler.redeliveryDelay || '500ms'}
                        onChange={(e) =>
                          onUpdateRoute((r) => ({
                            ...r,
                            errorHandler: { ...r.errorHandler!, redeliveryDelay: e.target.value },
                          }))
                        }
                        className="w-full rounded border border-slate-800 bg-slate-950 px-2 py-1 font-mono text-slate-100"
                      />
                    </div>
                    <div>
                      <label className="mb-1 block text-slate-400">Backoff ×</label>
                      <input
                        type="number"
                        step="0.5"
                        min={0}
                        value={route.errorHandler.backOffMultiplier ?? 2}
                        onChange={(e) =>
                          onUpdateRoute((r) => ({
                            ...r,
                            errorHandler: { ...r.errorHandler!, backOffMultiplier: Number(e.target.value) },
                          }))
                        }
                        className="w-full rounded border border-slate-800 bg-slate-950 px-2 py-1 font-mono text-slate-100"
                      />
                    </div>
                  </div>
                  <label className="flex items-center gap-2 pt-0.5 text-slate-300">
                    <input
                      type="checkbox"
                      checked={route.errorHandler.handled ?? true}
                      onChange={(e) =>
                        onUpdateRoute((r) => ({
                          ...r,
                          errorHandler: { ...r.errorHandler!, handled: e.target.checked },
                        }))
                      }
                      className="rounded border-slate-700 bg-slate-950"
                    />
                    Handled (suppress error after DLQ)
                  </label>
                </div>
              )}
            </section>
          )}

          <section className="space-y-3 border-t border-slate-800 pt-4">
            <div className="text-[11px] font-semibold uppercase tracking-wider text-yellow-400">
              Siroq Manifest (mediation.yaml)
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Mediation Name</label>
              <input
                value={project.metadata.name}
                onChange={(e) => onUpdateProjectMeta((m) => ({ ...m, name: e.target.value }))}
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Description</label>
              <textarea
                rows={2}
                value={project.metadata.description || ''}
                onChange={(e) => onUpdateProjectMeta((m) => ({ ...m, description: e.target.value }))}
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="mb-1 block text-slate-400">Version</label>
                <input
                  value={project.siroq?.version || '1.0.0'}
                  onChange={(e) => onUpdateSiroqSpec((s) => ({ ...s, version: e.target.value }))}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="mb-1 block text-slate-400">Target Group</label>
                <input
                  value={project.siroq?.targetGroup || 'default'}
                  onChange={(e) => onUpdateSiroqSpec((s) => ({ ...s, targetGroup: e.target.value }))}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
            </div>
            <div className="space-y-1">
              <label className="flex items-center gap-2 text-slate-300">
                <input
                  type="checkbox"
                  checked={Boolean(project.siroq?.singleton)}
                  onChange={(e) => onUpdateSiroqSpec((s) => ({ ...s, singleton: e.target.checked }))}
                  className="rounded border-slate-700 bg-slate-950"
                />
                Singleton (NATS KV leader election)
              </label>
              {!project.siroq?.singleton && autoSingletonSchemes.length > 0 && (
                <div className="rounded border border-sky-500/30 bg-sky-500/10 px-2 py-1 text-[10px] text-sky-300">
                  Auto-singleton active in Siroq due to polling source: {autoSingletonSchemes.join(', ')}
                </div>
              )}
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Required Properties (comma-separated)</label>
              <input
                value={(project.siroq?.requiredProperties || []).join(', ')}
                onChange={(e) =>
                  onUpdateSiroqSpec((s) => ({
                    ...s,
                    requiredProperties: e.target.value
                      .split(',')
                      .map((v) => v.trim())
                      .filter(Boolean),
                  }))
                }
                placeholder="vat.rate, api.url"
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Required Secrets (comma-separated)</label>
              <input
                value={(project.siroq?.requiredSecrets || []).join(', ')}
                onChange={(e) =>
                  onUpdateSiroqSpec((s) => ({
                    ...s,
                    requiredSecrets: e.target.value
                      .split(',')
                      .map((v) => v.trim())
                      .filter(Boolean),
                  }))
                }
                placeholder="api.token"
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
              />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="mb-1 block text-slate-400">Audit Level</label>
                <select
                  value={project.siroq?.audit?.level || 'ON_ERROR'}
                  onChange={(e) =>
                    onUpdateSiroqSpec((s) => ({
                      ...s,
                      audit: { ...(s.audit || {}), level: e.target.value as 'OFF' | 'METADATA' | 'ON_ERROR' | 'FULL' },
                    }))
                  }
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2 py-1.5 text-slate-100"
                >
                  <option value="OFF">OFF</option>
                  <option value="METADATA">METADATA</option>
                  <option value="ON_ERROR">ON_ERROR</option>
                  <option value="FULL">FULL</option>
                </select>
              </div>
              <div>
                <label className="mb-1 block text-slate-400">Retention (days)</label>
                <input
                  type="number"
                  min={1}
                  value={project.siroq?.audit?.retentionDays ?? 30}
                  onChange={(e) =>
                    onUpdateSiroqSpec((s) => ({
                      ...s,
                      audit: { ...(s.audit || {}), retentionDays: Number(e.target.value) },
                    }))
                  }
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2 py-1.5 font-mono text-slate-100"
                />
              </div>
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Audit Max Payload (bytes)</label>
              <input
                type="number"
                min={0}
                step={1024}
                value={project.siroq?.audit?.maxPayloadBytes ?? 65536}
                onChange={(e) =>
                  onUpdateSiroqSpec((s) => ({
                    ...s,
                    audit: { ...(s.audit || {}), maxPayloadBytes: Number(e.target.value) },
                  }))
                }
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100"
              />
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Audit Mask Headers</label>
              <input
                value={(project.siroq?.audit?.maskHeaders || []).join(', ')}
                onChange={(e) =>
                  onUpdateSiroqSpec((s) => ({
                    ...s,
                    audit: {
                      ...(s.audit || {}),
                      maskHeaders: e.target.value
                        .split(',')
                        .map((v) => v.trim())
                        .filter(Boolean),
                    },
                  }))
                }
                placeholder="Authorization, X-Api-Key"
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100"
              />
            </div>
            <div>
              <label className="mb-1 block text-slate-400">Audit Mask JSONPaths</label>
              <input
                value={(project.siroq?.audit?.maskJsonPaths || []).join(', ')}
                onChange={(e) =>
                  onUpdateSiroqSpec((s) => ({
                    ...s,
                    audit: {
                      ...(s.audit || {}),
                      maskJsonPaths: e.target.value
                        .split(',')
                        .map((v) => v.trim())
                        .filter(Boolean),
                    },
                  }))
                }
                placeholder="$.customer.iban, $.card.cvv"
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100"
              />
            </div>
          </section>
        </div>
      </aside>
    )
  }

  const eipSpec = catalog.eips.find((e) => e.type === selectedNode.type)
  const compSpec =
    selectedNode.type === 'endpoint.from' || selectedNode.type === 'endpoint.to'
      ? catalog.components.find((c) => c.scheme === selectedNode.component) ||
        catalog.components.find((c) => c.scheme === 'generic')
      : undefined

  const fields: FieldSchema[] = eipSpec?.fields || compSpec?.fields || []

  const setConfigValue = (key: string, value: unknown) => {
    onUpdateNode(selectedNode.id, (n) => ({
      ...n,
      config: { ...(n.config || {}), [key]: value },
    }))
  }

  return (
    <aside className="flex w-80 shrink-0 flex-col border-l border-slate-800 bg-slate-900/80">
      <div className="flex items-center justify-between border-b border-slate-800 px-4 py-3">
        <div>
          <div className="text-xs font-semibold text-slate-100">{eipSpec?.name || compSpec?.name || selectedNode.type}</div>
          <div className="font-mono text-[10px] text-slate-500">id: {selectedNode.id}</div>
        </div>
        <button
          onClick={() => onDeleteNode(selectedNode.id)}
          title="Delete node"
          className="rounded-lg p-1.5 text-slate-400 transition hover:bg-rose-500/15 hover:text-rose-400"
        >
          <Trash2 className="h-4 w-4" />
        </button>
      </div>

      <div className="flex-1 space-y-4 overflow-y-auto p-4 text-xs">
        {(eipSpec?.description || compSpec?.description) && (
          <p className="rounded-lg border border-slate-800 bg-slate-950/60 p-2.5 text-[11px] leading-relaxed text-slate-400">
            {eipSpec?.description || compSpec?.description}
          </p>
        )}

        <div>
          <label className="mb-1 block font-medium text-slate-300">Label</label>
          <input
            value={selectedNode.label}
            onChange={(e) => onUpdateNode(selectedNode.id, (n) => ({ ...n, label: e.target.value }))}
            className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-slate-100 focus:border-sky-500 focus:outline-none"
          />
        </div>

        {fields.map((field) => {
          const val = selectedNode.config?.[field.key]

          if (field.type === 'boolean') {
            return (
              <label key={field.key} className="flex items-center gap-2 text-slate-300">
                <input
                  type="checkbox"
                  checked={Boolean(val ?? field.default)}
                  onChange={(e) => setConfigValue(field.key, e.target.checked)}
                  className="rounded border-slate-700 bg-slate-950"
                />
                {field.label}
              </label>
            )
          }

          if (field.type === 'select') {
            return (
              <div key={field.key}>
                <label className="mb-1 block font-medium text-slate-300">{field.label}</label>
                <select
                  value={String(val ?? field.default ?? '')}
                  onChange={(e) => setConfigValue(field.key, e.target.value)}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 text-slate-100 focus:border-sky-500 focus:outline-none"
                >
                  {(field.options || []).map((opt) => (
                    <option key={opt} value={opt}>
                      {opt}
                    </option>
                  ))}
                </select>
              </div>
            )
          }

          if (field.type === 'number') {
            return (
              <div key={field.key}>
                <label className="mb-1 block font-medium text-slate-300">{field.label}</label>
                <input
                  type="number"
                  value={Number(val ?? field.default ?? 0)}
                  onChange={(e) => setConfigValue(field.key, Number(e.target.value))}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 focus:border-sky-500 focus:outline-none"
                />
              </div>
            )
          }

          if (field.type === 'textarea') {
            return (
              <div key={field.key}>
                <label className="mb-1 block font-medium text-slate-300">{field.label}</label>
                <textarea
                  rows={8}
                  spellCheck={false}
                  value={String(val ?? field.default ?? '')}
                  placeholder={field.placeholder}
                  onChange={(e) => setConfigValue(field.key, e.target.value)}
                  className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-[11px] leading-relaxed text-slate-100 placeholder:text-slate-600 focus:border-sky-500 focus:outline-none"
                />
              </div>
            )
          }

          if (field.type === 'branches') {
            const branches: ChoiceBranch[] = (val as ChoiceBranch[] | undefined) || []
            const hasOtherwise = branches.some((b) => b.otherwise)

            const updateBranch = (idx: number, patch: Partial<ChoiceBranch>) => {
              const next = branches.map((b, i) => (i === idx ? { ...b, ...patch } : b))
              setConfigValue('branches', next)
            }
            const addWhen = () => {
              const whenCount = branches.filter((b) => !b.otherwise).length
              const newBranch: ChoiceBranch = {
                id: `when-${Date.now().toString(36)}`,
                label: `When ${whenCount + 1}`,
                expression: "${body != ''}",
              }
              const withoutOtherwise = branches.filter((b) => !b.otherwise)
              const otherwise = branches.filter((b) => b.otherwise)
              setConfigValue('branches', [...withoutOtherwise, newBranch, ...otherwise])
            }
            const toggleOtherwise = () => {
              if (hasOtherwise) {
                setConfigValue(
                  'branches',
                  branches.filter((b) => !b.otherwise),
                )
              } else {
                setConfigValue('branches', [
                  ...branches,
                  { id: 'otherwise', label: 'Otherwise', otherwise: true },
                ])
              }
            }
            const removeBranch = (idx: number) => {
              setConfigValue(
                'branches',
                branches.filter((_, i) => i !== idx),
              )
            }

            return (
              <div key={field.key} className="space-y-2">
                <div className="flex items-center justify-between gap-1">
                  <label className="font-medium text-slate-300">{field.label}</label>
                  <div className="flex items-center gap-1">
                    <button
                      type="button"
                      onClick={addWhen}
                      className="inline-flex items-center gap-1 rounded bg-amber-500/15 px-2 py-0.5 text-[11px] font-medium text-amber-300 hover:bg-amber-500/25"
                    >
                      <Plus className="h-3 w-3" /> When
                    </button>
                    <button
                      type="button"
                      onClick={toggleOtherwise}
                      className="rounded bg-slate-800 px-2 py-0.5 text-[10px] font-medium text-slate-300 hover:bg-slate-700"
                    >
                      {hasOtherwise ? '− Otherwise' : '+ Otherwise'}
                    </button>
                  </div>
                </div>
                <div className="space-y-2">
                  {branches.map((b, idx) => (
                    <div key={b.id} className="space-y-1.5 rounded-lg border border-slate-800 bg-slate-950/70 p-2.5">
                      <div className="flex items-center justify-between gap-2">
                        <input
                          value={b.label || ''}
                          onChange={(e) => updateBranch(idx, { label: e.target.value })}
                          placeholder={b.otherwise ? 'Otherwise' : 'Branch label'}
                          className="flex-1 rounded border border-slate-800 bg-slate-900 px-2 py-1 text-[11px] text-slate-100"
                        />
                        <button
                          type="button"
                          onClick={() => removeBranch(idx)}
                          className="text-slate-500 hover:text-rose-400"
                          title="Remove branch"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </button>
                      </div>
                      {!b.otherwise ? (
                        <input
                          value={b.expression || ''}
                          onChange={(e) => updateBranch(idx, { expression: e.target.value })}
                          placeholder="${header.X-Order-Tier} == 'VIP'"
                          className="w-full rounded border border-slate-800 bg-slate-900 px-2 py-1 font-mono text-[11px] text-amber-200"
                        />
                      ) : (
                        <div className="text-[10px] italic text-slate-500">Default fallback branch (Otherwise)</div>
                      )}
                    </div>
                  ))}
                </div>
              </div>
            )
          }

          const strVal = String(val ?? field.default ?? '')
          return (
            <div key={field.key}>
              <label className="mb-1 block font-medium text-slate-300">{field.label}</label>
              <input
                value={strVal}
                placeholder={field.placeholder}
                onChange={(e) => setConfigValue(field.key, e.target.value)}
                className="w-full rounded-lg border border-slate-800 bg-slate-950 px-2.5 py-1.5 font-mono text-slate-100 placeholder:text-slate-600 focus:border-sky-500 focus:outline-none"
              />
              {field.type === 'simple' && (
                <div className="mt-1.5 flex flex-wrap gap-1">
                  {SIMPLE_SNIPPETS.map((snip) => (
                    <button
                      key={snip}
                      type="button"
                      onClick={() => setConfigValue(field.key, strVal ? `${strVal} ${snip}` : snip)}
                      className="rounded bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] text-sky-300 hover:bg-slate-700"
                    >
                      {snip}
                    </button>
                  ))}
                </div>
              )}
              {compSpec && field.key === 'uri' && compSpec.uriExample && (
                <div className="mt-1 break-all font-mono text-[10px] text-slate-500">Example: {compSpec.uriExample}</div>
              )}
              {selectedNode.type === 'eip.script' && field.key === 'script' && onOpenScript && strVal && (
                <button
                  type="button"
                  onClick={() => onOpenScript(strVal)}
                  className="mt-2 inline-flex items-center gap-1.5 rounded-lg bg-yellow-500/15 px-2.5 py-1 text-[11px] font-medium text-yellow-300 hover:bg-yellow-500/25"
                >
                  Open scripts/{strVal.replace(/\.js$/, '')}.js in editor
                </button>
              )}
            </div>
          )
        })}
      </div>
    </aside>
  )
}
