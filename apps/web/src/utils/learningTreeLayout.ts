import type { LearningNodeStatus, LearningPathNodeItem, LearningProblemSummary } from '@/api/types'

import { splitLearningProblems } from './learning'

export interface LearningTreeLayoutOptions {
  nodeSlotWidth?: number
  siblingGap?: number
  rootGap?: number
  levelGap?: number
  radialStepX?: number
  radialStepY?: number
  paddingX?: number
  paddingTop?: number
  paddingBottom?: number
  nodeSizeRoot?: number
  nodeSizeD1?: number
  nodeSizeD2?: number
  nodeSizeD3Plus?: number
}

export interface LearningTreeLayoutNode {
  node: LearningPathNodeItem
  id: number
  parentId: number | null
  depth: number
  x: number
  y: number
  size: number
  width: number
  children: LearningTreeLayoutNode[]
}

export interface LearningTreeLayoutEdge {
  parentId: number
  childId: number
  path: string
  status: LearningNodeStatus
}

export interface LearningTreeLayout {
  roots: LearningTreeLayoutNode[]
  nodes: LearningTreeLayoutNode[]
  edges: LearningTreeLayoutEdge[]
  width: number
  height: number
}

export interface LearningLeafPlacement {
  key: string
  problem: LearningProblemSummary | null
  moreCount: number
  x: number
  y: number
}

export const DEFAULT_LEARNING_TREE_LAYOUT: Required<LearningTreeLayoutOptions> = {
  nodeSlotWidth: 152,
  siblingGap: 28,
  rootGap: 56,
  levelGap: 126,
  radialStepX: 168,
  radialStepY: 112,
  paddingX: 110,
  paddingTop: 90,
  paddingBottom: 90,
  nodeSizeRoot: 60,
  nodeSizeD1: 54,
  nodeSizeD2: 46,
  nodeSizeD3Plus: 42,
}

const LEAF_WIDTH = 128
const LEAF_HEIGHT = 34
const LEAF_GAP = 8
const LEAF_RISE = 58
const LEAF_ARC_LIFT = 14
const SIDE_COLUMN_GAP = 16
const SIDE_ROW_GAP = LEAF_HEIGHT + 6

const MIN_FIT_SCALE = 0.05
const ROOT_RING_FACTOR = 0.55

interface AngleAllocation {
  angle: number
  span: number
}

function subtreeNodeCount(layoutNode: LearningTreeLayoutNode): number {
  return 1 + layoutNode.children.reduce((sum, child) => sum + subtreeNodeCount(child), 0)
}

/**
 * Distributes sibling subtrees in an angular sector. A single child keeps the
 * parent's ray; multiple children split the sector by subtree size with a small
 * gap so star rays stay visually distinct.
 */
function allocateAngles(
  weights: number[],
  centerAngle: number,
  span: number,
  closed: boolean,
): AngleAllocation[] {
  const count = weights.length
  if (count === 0) return []
  if (count === 1) {
    return [{ angle: centerAngle, span: Math.min(span, Math.PI * 2) }]
  }
  const totalWeight = weights.reduce((sum, weight) => sum + Math.max(1, weight), 0)
  const gap = Math.min(0.14, (span * 0.06) / Math.max(1, closed ? count : count - 1))
  const usable = Math.max(0, span - gap * (closed ? count : count - 1))
  let cursor = centerAngle - span / 2 + (closed ? gap / 2 : 0)
  const allocations: AngleAllocation[] = []
  for (const weight of weights) {
    const segment = (usable * Math.max(1, weight)) / totalWeight
    allocations.push({ angle: cursor + segment / 2, span: segment })
    cursor += segment + gap
  }
  return allocations
}

function computeDepthFactors(
  nodes: LearningTreeLayoutNode[],
  config: Required<LearningTreeLayoutOptions>,
  multipleRoots: boolean,
): Map<number, number> {
  const counts = new Map<number, number>()
  let maxDepth = 0
  for (const node of nodes) {
    counts.set(node.depth, (counts.get(node.depth) ?? 0) + 1)
    maxDepth = Math.max(maxDepth, node.depth)
  }
  const averageStep = Math.max(80, (config.radialStepX + config.radialStepY) / 2)
  const factors = new Map<number, number>()
  let previous = 0
  for (let depth = 0; depth <= maxDepth; depth += 1) {
    const count = counts.get(depth) ?? 0
    const spacing = nodeSizeForDepth(depth, config) + 24
    const required = Math.max(1, (count * spacing) / (2 * Math.PI * averageStep))
    if (depth === 0) {
      previous = multipleRoots ? ROOT_RING_FACTOR * required : 0
    } else {
      previous += required
    }
    factors.set(depth, previous)
  }
  return factors
}

function defaultBounds(
  nodes: LearningTreeLayoutNode[],
  config: Required<LearningTreeLayoutOptions>,
): { minX: number; maxX: number; minY: number; maxY: number } {
  if (nodes.length === 0) {
    return { minX: 0, maxX: 0, minY: 0, maxY: 0 }
  }
  let minX = Number.POSITIVE_INFINITY
  let maxX = Number.NEGATIVE_INFINITY
  let minY = Number.POSITIVE_INFINITY
  let maxY = Number.NEGATIVE_INFINITY
  for (const node of nodes) {
    const half = node.size / 2
    minX = Math.min(minX, node.x - half)
    maxX = Math.max(maxX, node.x + half)
    minY = Math.min(minY, node.y - half)
    maxY = Math.max(maxY, node.y + half)
  }
  // Leave room for the title/status label below each node.
  minX -= Math.max(0, (150 - config.nodeSizeRoot) / 2)
  maxX += Math.max(0, (150 - config.nodeSizeRoot) / 2)
  maxY += 48
  return { minX, maxX, minY, maxY }
}

/** Builds a radial star-chain layout that can be fitted into one viewport. */
export function buildLearningTreeLayout(
  nodes: LearningPathNodeItem[],
  options: LearningTreeLayoutOptions = {},
): LearningTreeLayout {
  const config: Required<LearningTreeLayoutOptions> = {
    ...DEFAULT_LEARNING_TREE_LAYOUT,
    ...options,
  }
  const roots = nodes.map((item) => measureNode(item, 0, null, config))
  if (roots.length === 0) {
    return { roots, nodes: [], edges: [], width: 0, height: 0 }
  }

  const multipleRoots = roots.length > 1
  const allNodes: LearningTreeLayoutNode[] = []
  const collect = (layoutNode: LearningTreeLayoutNode) => {
    allNodes.push(layoutNode)
    for (const child of layoutNode.children) collect(child)
  }
  for (const root of roots) collect(root)
  const depthFactors = computeDepthFactors(allNodes, config, multipleRoots)

  const placeChildren = (
    children: LearningTreeLayoutNode[],
    centerAngle: number,
    span: number,
    closed: boolean,
  ) => {
    if (children.length === 0) return
    const allocations = allocateAngles(
      children.map((child) => subtreeNodeCount(child)),
      centerAngle,
      span,
      closed,
    )
    children.forEach((child, index) => {
      const allocation = allocations[index]
      const factor = depthFactors.get(child.depth) ?? child.depth
      child.x = Math.cos(allocation.angle) * config.radialStepX * factor
      child.y = Math.sin(allocation.angle) * config.radialStepY * factor
      placeChildren(child.children, allocation.angle, allocation.span, false)
    })
  }

  if (!multipleRoots) {
    const root = roots[0]
    root.x = 0
    root.y = 0
    placeChildren(root.children, -Math.PI / 2, Math.PI * 2, true)
  } else {
    const rootAngles = allocateAngles(
      roots.map((root) => subtreeNodeCount(root)),
      -Math.PI / 2,
      Math.PI * 2,
      true,
    )
    const rootFactor = depthFactors.get(0) ?? ROOT_RING_FACTOR
    roots.forEach((root, index) => {
      const allocation = rootAngles[index]
      root.x = Math.cos(allocation.angle) * config.radialStepX * rootFactor
      root.y = Math.sin(allocation.angle) * config.radialStepY * rootFactor
      placeChildren(root.children, allocation.angle, allocation.span, false)
    })
  }

  const bounds = defaultBounds(allNodes, config)
  const width = Math.max(240, bounds.maxX - bounds.minX + config.paddingX * 2)
  const height = Math.max(200, bounds.maxY - bounds.minY + config.paddingTop + config.paddingBottom)
  const offsetX = config.paddingX - bounds.minX
  const offsetY = config.paddingTop - bounds.minY
  for (const node of allNodes) {
    node.x += offsetX
    node.y += offsetY
  }

  const edges: LearningTreeLayoutEdge[] = []
  for (const parent of allNodes) {
    for (const child of parent.children) {
      edges.push({
        parentId: parent.id,
        childId: child.id,
        path: buildLearningBranchPath(parent.x, parent.y, child.x, child.y),
        status: child.node.status,
      })
    }
  }
  return { roots, nodes: allNodes, edges, width, height }
}

export function buildLearningBranchPath(
  parentX: number,
  parentY: number,
  childX: number,
  childY: number,
): string {
  const dx = childX - parentX
  const dy = childY - parentY
  const distance = Math.hypot(dx, dy)
  const bend = Math.min(52, distance * 0.16)
  const normalX = distance > 0 ? -dy / distance : 0
  const normalY = distance > 0 ? dx / distance : 0
  const control1X = parentX + dx * 0.34 + normalX * bend
  const control1Y = parentY + dy * 0.34 + normalY * bend
  const control2X = parentX + dx * 0.68 + normalX * bend
  const control2Y = parentY + dy * 0.68 + normalY * bend

  return `M${parentX} ${parentY}C${control1X} ${control1Y} ${control2X} ${control2Y} ${childX} ${childY}`
}

/**
 * Computes the scale that fits the whole graph into the viewport. Unlike the
 * old tree layout there is no 0.7 floor, so large paths never require
 * horizontal scrolling.
 */
export function computeLearningTreeFitScale(
  canvasWidth: number,
  canvasHeight: number,
  viewportWidth: number,
  viewportHeight: number,
  minScale = MIN_FIT_SCALE,
): number {
  if (canvasWidth <= 0 || canvasHeight <= 0) return 1
  if (viewportWidth <= 0 || viewportHeight <= 0) return 1

  const availableWidth = Math.max(1, viewportWidth - 24)
  const availableHeight = Math.max(1, viewportHeight - 24)
  const scale = Math.min(availableWidth / canvasWidth, availableHeight / canvasHeight)
  return Math.min(1, Math.max(minScale, scale))
}

export function buildLearningLeafPlacements(
  layoutNode: LearningTreeLayoutNode,
  problems: LearningProblemSummary[],
  canvasWidth: number,
  canvasHeight: number,
): LearningLeafPlacement[] {
  const { visible, more } = splitLearningProblems(problems)
  const entries: Array<Omit<LearningLeafPlacement, 'x' | 'y'>> = visible.map((problem) => ({
    key: `problem:${problem.problemId}`,
    problem,
    moreCount: 0,
  }))
  if (more > 0) {
    entries.push({ key: `more:${layoutNode.id}`, problem: null, moreCount: more })
  }
  if (entries.length === 0) return []

  // Keep the whole leaf box inside the canvas. On canvases smaller than a
  // leaf, fall back to centering the box on the available axis.
  const halfWidth = Math.min(LEAF_WIDTH / 2, canvasWidth / 2)
  const halfHeight = Math.min(LEAF_HEIGHT / 2, canvasHeight / 2)
  const clampX = (value: number) => Math.max(halfWidth, Math.min(canvasWidth - halfWidth, value))
  const clampY = (value: number) => Math.max(halfHeight, Math.min(canvasHeight - halfHeight, value))

  const count = entries.length
  const totalWidth = count * LEAF_WIDTH + (count - 1) * LEAF_GAP
  const topEdge = layoutNode.y - layoutNode.size / 2 - LEAF_RISE - LEAF_ARC_LIFT - halfHeight
  const fitsAbove = topEdge >= 0 && totalWidth <= canvasWidth - halfWidth * 2

  if (fitsAbove) {
    const left = Math.max(
      halfWidth,
      Math.min(canvasWidth - halfWidth - totalWidth, layoutNode.x - totalWidth / 2),
    )
    const center = (count - 1) / 2

    return entries.map((entry, index) => {
      const lift = LEAF_ARC_LIFT * (1 - Math.abs(index - center) / Math.max(center, 1))

      return {
        ...entry,
        x: clampX(left + LEAF_WIDTH / 2 + index * (LEAF_WIDTH + LEAF_GAP)),
        y: clampY(layoutNode.y - layoutNode.size / 2 - LEAF_RISE - lift),
      }
    })
  }

  const leftX = layoutNode.x - layoutNode.size / 2 - SIDE_COLUMN_GAP - LEAF_WIDTH / 2
  const rightX = layoutNode.x + layoutNode.size / 2 + SIDE_COLUMN_GAP + LEAF_WIDTH / 2
  const rowCount = Math.ceil(count / 2)
  const columnHeight = (rowCount - 1) * SIDE_ROW_GAP
  const bottomLimit = canvasHeight - halfHeight
  let startY = layoutNode.y
  if (startY + columnHeight > bottomLimit) startY = bottomLimit - columnHeight
  if (startY < halfHeight) startY = halfHeight

  return entries.map((entry, index) => {
    const row = Math.floor(index / 2)

    return {
      ...entry,
      x: clampX(index % 2 === 0 ? leftX : rightX),
      y: clampY(startY + row * SIDE_ROW_GAP),
    }
  })
}

export function createSeededRandom(seed: number): () => number {
  let state = seed >>> 0

  return () => {
    state = (state + 0x6d2b79f5) >>> 0
    let value = state
    value = Math.imul(value ^ (value >>> 15), value | 1)
    value ^= value + Math.imul(value ^ (value >>> 7), value | 61)
    return ((value ^ (value >>> 14)) >>> 0) / 4294967296
  }
}

function nodeSizeForDepth(depth: number, config: Required<LearningTreeLayoutOptions>): number {
  if (depth === 0) return config.nodeSizeRoot
  if (depth === 1) return config.nodeSizeD1
  if (depth === 2) return config.nodeSizeD2
  return config.nodeSizeD3Plus
}

function measureNode(
  item: LearningPathNodeItem,
  depth: number,
  parentId: number | null,
  config: Required<LearningTreeLayoutOptions>,
): LearningTreeLayoutNode {
  const children = item.children.map((child) => measureNode(child, depth + 1, item.id, config))
  return {
    node: item,
    id: item.id,
    parentId,
    depth,
    x: 0,
    y: 0,
    size: nodeSizeForDepth(depth, config),
    width: config.nodeSlotWidth,
    children,
  }
}
