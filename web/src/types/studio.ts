export interface ProjectMetadata {
  name: string
  description?: string
}

export interface SiroqAuditSpec {
  level?: 'OFF' | 'METADATA' | 'ON_ERROR' | 'FULL'
  maxPayloadBytes?: number
  retentionDays?: number
  maskHeaders?: string[]
  maskJsonPaths?: string[]
}

export interface SiroqSpec {
  version?: string
  targetGroup?: string
  singleton?: boolean
  requiredProperties?: string[]
  requiredSecrets?: string[]
  audit?: SiroqAuditSpec
}

export interface ErrorHandlerSpec {
  type: 'none' | 'deadLetterChannel'
  deadLetterUri?: string
  maxRedeliveries?: number
  redeliveryDelay?: string
  backOffMultiplier?: number
  handled?: boolean
}

export interface Position {
  x: number
  y: number
}

export interface StudioNodeModel {
  id: string
  type: string
  component?: string
  label: string
  position: Position
  config?: Record<string, unknown>
}

export interface StudioEdgeModel {
  id: string
  source: string
  sourceHandle?: string
  target: string
  targetHandle?: string
}

export interface ChoiceBranch {
  id: string
  label?: string
  expression?: string
  otherwise?: boolean
}

export interface RouteModel {
  id: string
  description?: string
  sourceFile?: string
  errorHandler?: ErrorHandlerSpec
  nodes: StudioNodeModel[]
  edges: StudioEdgeModel[]
}

export interface MediationProject {
  apiVersion: string
  kind: string
  metadata: ProjectMetadata
  siroq: SiroqSpec
  routes: RouteModel[]
}

export interface FieldSchema {
  key: string
  label: string
  type: 'string' | 'textarea' | 'number' | 'boolean' | 'select' | 'simple' | 'branches'
  required?: boolean
  default?: unknown
  placeholder?: string
  description?: string
  options?: string[]
}

export interface ComponentSpec {
  scheme: string
  name: string
  category: string
  description: string
  canConsume: boolean
  canProduce: boolean
  core: boolean
  uriExample: string
  fields: FieldSchema[]
}

export interface EIPSpec {
  type: string
  name: string
  category: string
  description: string
  color: string
  fields: FieldSchema[]
}

export interface Catalog {
  components: ComponentSpec[]
  eips: EIPSpec[]
}

export interface Diagnostic {
  severity: 'error' | 'warning'
  routeId?: string
  nodeId?: string
  message: string
}

export interface ValidationResult {
  valid: boolean
  diagnostics: Diagnostic[]
}

export interface BundleFile {
  path: string
  content: string
  language: string
  preserveIfExists?: boolean
}

export interface BundleAsset {
  path: string
  kind: 'script' | 'unit' | 'test' | 'types'
  size: number
  content?: string
}

export interface SiroqTestResult {
  passed: boolean
  exitCode: number
  durationMs: number
  command: string
  output: string
  error?: string
}

export interface ProjectLoadResponse {
  project: MediationProject
  files: BundleFile[]
  path: string
  workspaceDir: string
  exists: boolean
  siroqBinAvailable: boolean
  validation: ValidationResult
}

export interface BrowseEntry {
  name: string
  path: string
  isSiroq: boolean
}

export interface BrowseResponse {
  dir: string
  parent?: string
  home?: string
  isSiroq: boolean
  entries: BrowseEntry[]
}
