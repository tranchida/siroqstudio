import type {
  BrowseResponse,
  BundleAsset,
  BundleFile,
  Catalog,
  MediationProject,
  ProjectLoadResponse,
  SiroqTestResult,
  ValidationResult,
} from '../types/studio'

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`)
  }
  return data as T
}

export const api = {
  getCatalog: () => request<Catalog>('/api/catalog'),

  getProject: () => request<ProjectLoadResponse>('/api/project'),

  saveProject: (project: MediationProject) =>
    request<{ saved: boolean; path: string; files: BundleFile[]; validation: ValidationResult }>('/api/project', {
      method: 'PUT',
      body: JSON.stringify(project),
    }),

  browseWorkspace: (dir?: string, showHidden = false) => {
    const params = new URLSearchParams()
    if (dir) params.set('dir', dir)
    if (showHidden) params.set('showHidden', 'true')
    const qs = params.toString()
    return request<BrowseResponse>(`/api/workspace/browse${qs ? `?${qs}` : ''}`)
  },

  openWorkspace: (dir: string, create = false) =>
    request<ProjectLoadResponse>('/api/workspace/open', {
      method: 'POST',
      body: JSON.stringify({ dir, create }),
    }),

  previewSiroq: (project: MediationProject) =>
    request<{ files: BundleFile[]; validation: ValidationResult }>('/api/siroq/preview', {
      method: 'POST',
      body: JSON.stringify(project),
    }),

  exportSiroq: (project: MediationProject, outputDir?: string) =>
    request<{ outputDir: string; written: string[]; preserved: string[] }>('/api/siroq/export', {
      method: 'POST',
      body: JSON.stringify({ project, outputDir }),
    }),

  listSiroqAssets: () => request<{ assets: BundleAsset[] }>('/api/siroq/assets'),

  readSiroqAsset: (path: string) =>
    request<BundleAsset>(`/api/siroq/asset?path=${encodeURIComponent(path)}`),

  writeSiroqAsset: (path: string, content: string) =>
    request<{ saved: boolean; path: string }>('/api/siroq/asset', {
      method: 'PUT',
      body: JSON.stringify({ path, content }),
    }),

  deleteSiroqAsset: (path: string) =>
    request<{ deleted: boolean; path: string }>(`/api/siroq/asset?path=${encodeURIComponent(path)}`, {
      method: 'DELETE',
    }),

  runSiroqTests: () =>
    request<SiroqTestResult>('/api/siroq/test', {
      method: 'POST',
    }),
}
