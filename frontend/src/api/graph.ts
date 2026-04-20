import request from '../utils/request'

export interface GraphNode {
  id: number
  title: string
}

export interface GraphEdge {
  source: number
  target: number | null
  label: string
}

export interface GraphResponse {
  nodes: GraphNode[]
  edges: GraphEdge[]
}

export function getGraph() {
  return request.get<GraphResponse>('/graph')
}
