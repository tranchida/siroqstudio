import { Handle, Position, type NodeProps } from '@xyflow/react'
import {
  AlertTriangle,
  ArrowRightCircle,
  Clock,
  Code2,
  FileCode2,
  Filter,
  GitBranch,
  OctagonX,
  PlayCircle,
  Radio,
  Scissors,
  Send,
  ShieldCheck,
  SlidersHorizontal,
  Sparkles,
  Terminal,
} from 'lucide-react'
import type { ChoiceBranch, Diagnostic, StudioNodeModel } from '../types/studio'

export interface StudioFlowNodeData extends Record<string, unknown> {
  model: StudioNodeModel
  diagnostics?: Diagnostic[]
}

function nodeAccent(type: string): { border: string; badge: string; label: string; Icon: typeof PlayCircle } {
  if (type === 'endpoint.from') {
    return { border: 'border-emerald-500/70', badge: 'bg-emerald-500/15 text-emerald-300', label: 'FROM', Icon: PlayCircle }
  }
  if (type === 'endpoint.to') {
    return { border: 'border-violet-500/70', badge: 'bg-violet-500/15 text-violet-300', label: 'TO', Icon: Send }
  }
  switch (type) {
    case 'eip.choice':
      return { border: 'border-amber-500/70', badge: 'bg-amber-500/15 text-amber-300', label: 'CHOICE', Icon: GitBranch }
    case 'eip.filter':
      return { border: 'border-amber-400/70', badge: 'bg-amber-400/15 text-amber-300', label: 'FILTER', Icon: Filter }
    case 'eip.split':
      return { border: 'border-amber-500/70', badge: 'bg-amber-500/15 text-amber-300', label: 'SPLIT', Icon: Scissors }
    case 'eip.validate':
    case 'eip.validateXSD':
      return { border: 'border-emerald-400/70', badge: 'bg-emerald-400/15 text-emerald-300', label: 'VALIDATE', Icon: ShieldCheck }
    case 'eip.setBody':
    case 'eip.setHeader':
    case 'eip.removeHeader':
    case 'eip.setProperty':
    case 'eip.removeProperty':
    case 'eip.transform':
      return { border: 'border-sky-500/70', badge: 'bg-sky-500/15 text-sky-300', label: 'TRANSFORM', Icon: Sparkles }
    case 'eip.toD':
    case 'eip.wireTap':
    case 'eip.enrich':
    case 'eip.pollEnrich':
      return { border: 'border-purple-500/70', badge: 'bg-purple-500/15 text-purple-300', label: 'ROUTE', Icon: Radio }
    case 'eip.delay':
    case 'eip.throttle':
      return { border: 'border-slate-400/70', badge: 'bg-slate-400/15 text-slate-300', label: 'CONTROL', Icon: Clock }
    case 'eip.stop':
      return { border: 'border-rose-400/70', badge: 'bg-rose-400/15 text-rose-300', label: 'STOP', Icon: OctagonX }
    case 'eip.marshal':
    case 'eip.unmarshal':
      return { border: 'border-teal-500/70', badge: 'bg-teal-500/15 text-teal-300', label: 'FORMAT', Icon: FileCode2 }
    case 'eip.log':
      return { border: 'border-indigo-500/70', badge: 'bg-indigo-500/15 text-indigo-300', label: 'LOG', Icon: Terminal }
    case 'eip.processRef':
      return { border: 'border-pink-500/70', badge: 'bg-pink-500/15 text-pink-300', label: 'PROCESS', Icon: Code2 }
    case 'eip.rawStep':
      return { border: 'border-slate-500/70', badge: 'bg-slate-500/15 text-slate-300', label: 'YAML STEP', Icon: Code2 }
    case 'eip.script':
      return { border: 'border-yellow-500/70', badge: 'bg-yellow-500/15 text-yellow-300', label: 'JS SCRIPT', Icon: FileCode2 }
    case 'eip.aggregate':
      return { border: 'border-orange-500/70', badge: 'bg-orange-500/15 text-orange-300', label: 'AGGREGATE', Icon: GitBranch }
    default:
      return { border: 'border-slate-600', badge: 'bg-slate-700 text-slate-200', label: 'STEP', Icon: SlidersHorizontal }
  }
}

function nodeSummary(m: StudioNodeModel): string {
  const cfg = m.config || {}
  if (typeof cfg.uri === 'string' && cfg.uri) return cfg.uri
  if (m.type === 'eip.setHeader' || m.type === 'eip.setProperty') {
    return `${String(cfg.name || 'key')} = ${String(cfg.expression || '')}`
  }
  if (m.type === 'eip.removeHeader' || m.type === 'eip.removeProperty') {
    return `remove: ${String(cfg.name || '')}`
  }
  if (m.type === 'eip.split') {
    return `${String(cfg.mode || 'tokenize')}: ${String(cfg.expression || '')}`
  }
  if (m.type === 'eip.throttle') {
    return `${String(cfg.maxRequests ?? 10)} / ${String(cfg.period || '1s')}`
  }
  if (m.type === 'eip.stop') {
    return 'halt exchange cleanly'
  }
  if (m.type === 'eip.rawStep') {
    const firstLine = String(cfg.yaml || '').split('\n')[0] || 'yaml'
    return firstLine.trim()
  }
  if (typeof cfg.expression === 'string' && cfg.expression) return cfg.expression
  if (typeof cfg.message === 'string' && cfg.message) return cfg.message
  if (typeof cfg.script === 'string' && cfg.script) return `script:${cfg.script}`
  if (m.type === 'eip.aggregate') {
    const corr = String(cfg.correlationExpression || '')
    const repo = String(cfg.aggregationRepository || 'memory')
    return `${corr} · ${repo}`
  }
  if (typeof cfg.ref === 'string' && cfg.ref) return `ref: ${cfg.ref}`
  if (typeof cfg.schemaPath === 'string' && cfg.schemaPath) return `xsd: ${cfg.schemaPath}`
  if (typeof cfg.format === 'string' && cfg.format) return `format: ${cfg.format}`
  if (typeof cfg.duration === 'string' && cfg.duration) return `delay: ${cfg.duration}`
  if (m.type === 'eip.choice') {
    const branches = (cfg.branches as ChoiceBranch[] | undefined) || []
    return `${branches.length} branch${branches.length === 1 ? '' : 'es'}`
  }
  return m.type
}

export function StudioNode({ data, selected }: NodeProps) {
  const { model, diagnostics = [] } = data as StudioFlowNodeData
  const { border, badge, label, Icon } = nodeAccent(model.type)
  const isFrom = model.type === 'endpoint.from'
  const isChoice = model.type === 'eip.choice'
  const isStop = model.type === 'eip.stop'
  const branches: ChoiceBranch[] = isChoice
    ? ((model.config?.branches as ChoiceBranch[] | undefined) || [
        { id: 'when-0', label: 'When', expression: "${body != ''}" },
        { id: 'otherwise', label: 'Otherwise', otherwise: true },
      ])
    : []

  const hasError = diagnostics.some((d) => d.severity === 'error')
  const hasWarn = diagnostics.some((d) => d.severity === 'warning')

  return (
    <div
      className={[
        'relative min-w-[215px] max-w-[250px] rounded-xl border bg-slate-900/95 px-3 py-2.5 text-slate-100 shadow-md transition-all',
        selected ? 'border-sky-400 ring-2 ring-sky-400/40' : border,
      ].join(' ')}
    >
      {!isFrom && (
        <Handle
          type="target"
          position={Position.Left}
          id="in"
          className="!h-3 !w-3 !border-2 !border-slate-900 !bg-slate-400 hover:!bg-sky-400"
        />
      )}

      <div className="flex items-center justify-between gap-2">
        <span className={`inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[10px] font-semibold tracking-wider ${badge}`}>
          <Icon className="h-3 w-3" />
          {model.component ? `${label} · ${model.component.toUpperCase()}` : label}
        </span>

        {(hasError || hasWarn) && (
          <span
            title={diagnostics.map((d) => d.message).join('\n')}
            className={hasError ? 'text-rose-400' : 'text-amber-400'}
          >
            <AlertTriangle className="h-3.5 w-3.5" />
          </span>
        )}
      </div>

      <div className="mt-1.5 truncate text-xs font-semibold text-slate-100">{model.label}</div>
      <div className="mt-0.5 truncate font-mono text-[11px] text-slate-400" title={nodeSummary(model)}>
        {nodeSummary(model)}
      </div>

      {isChoice ? (
        <div className="mt-2.5 space-y-1.5 border-t border-slate-800 pt-2">
          {branches.map((b) => (
            <div
              key={b.id}
              className="relative flex items-center justify-between rounded bg-slate-800/70 px-1.5 py-0.5 text-[10px] text-slate-300"
            >
              <span className="truncate pr-2 font-mono">
                {b.otherwise ? 'otherwise' : b.label || b.expression || b.id}
              </span>
              <ArrowRightCircle className="h-3 w-3 shrink-0 opacity-60" />
              <Handle
                type="source"
                position={Position.Right}
                id={b.id}
                style={{ right: -16, top: '50%' }}
                className="!h-2.5 !w-2.5 !border-2 !border-slate-900 !bg-amber-400 hover:!bg-sky-400"
              />
            </div>
          ))}
          <div className="relative flex items-center justify-between rounded bg-slate-900/80 px-1.5 py-0.5 text-[10px] text-slate-400">
            <span className="truncate pr-2 font-mono italic">after choice</span>
            <Handle
              type="source"
              position={Position.Right}
              id="out"
              style={{ right: -16, top: '50%' }}
              className="!h-2.5 !w-2.5 !border-2 !border-slate-900 !bg-slate-400 hover:!bg-sky-400"
            />
          </div>
        </div>
      ) : !isStop ? (
        <Handle
          type="source"
          position={Position.Right}
          id="out"
          className="!h-3 !w-3 !border-2 !border-slate-900 !bg-slate-400 hover:!bg-sky-400"
        />
      ) : null}
    </div>
  )
}
