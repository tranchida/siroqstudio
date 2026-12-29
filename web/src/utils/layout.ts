import dagre from '@dagrejs/dagre'
import type { ChoiceBranch, StudioEdgeModel, StudioNodeModel } from '../types/studio'

const NODE_WIDTH = 230
const NODE_HEIGHT = 86

function estimateNodeHeight(n: StudioNodeModel): number {
  if (n.type === 'eip.choice') {
    const branches = (n.config?.branches as ChoiceBranch[] | undefined) || []
    return 96 + Math.max(branches.length, 2) * 26 + 24
  }
  return NODE_HEIGHT
}

export function autoLayoutRoute(
  nodes: StudioNodeModel[],
  edges: StudioEdgeModel[],
): StudioNodeModel[] {
  const g = new dagre.graphlib.Graph()
  g.setDefaultEdgeLabel(() => ({}))
  g.setGraph({ rankdir: 'LR', nodesep: 64, ranksep: 96, marginx: 40, marginy: 40 })

  for (const n of nodes) {
    g.setNode(n.id, { width: NODE_WIDTH, height: estimateNodeHeight(n) })
  }
  for (const e of edges) {
    g.setEdge(e.source, e.target)
  }

  dagre.layout(g)

  return nodes.map((n) => {
    const pos = g.node(n.id)
    if (!pos) return n
    const height = estimateNodeHeight(n)
    return {
      ...n,
      position: {
        x: Math.round(pos.x - NODE_WIDTH / 2),
        y: Math.round(pos.y - height / 2),
      },
    }
  })
}
