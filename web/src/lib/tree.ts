import { hierarchy, pack, type HierarchyCircularNode } from 'd3-hierarchy'
import type { FileInfo } from '../types'

export interface TreeDatum {
  name: string
  path: string
  file?: number // index into report.files for leaves
  loc?: number
  children?: TreeDatum[]
}

export type PackNode = HierarchyCircularNode<TreeDatum>

/** Builds a folder tree from slash-separated paths. */
export function buildTree(files: FileInfo[], rootName: string): TreeDatum {
  const root: TreeDatum = { name: rootName, path: '', children: [] }
  const dirs = new Map<string, TreeDatum>([['', root]])
  files.forEach((f, i) => {
    const parts = f.path.split('/')
    let parent = root
    for (let d = 0; d < parts.length - 1; d++) {
      const path = parts.slice(0, d + 1).join('/')
      let dir = dirs.get(path)
      if (!dir) {
        dir = { name: parts[d]!, path, children: [] }
        dirs.set(path, dir)
        parent.children!.push(dir)
      }
      parent = dir
    }
    parent.children!.push({ name: parts[parts.length - 1]!, path: f.path, file: i, loc: f.loc })
  })
  collapse(root)
  return root
}

/** Merges single-child folder chains ("src" > "main" > "java") into one node. */
function collapse(node: TreeDatum) {
  if (!node.children) return
  for (let i = 0; i < node.children.length; i++) {
    let child = node.children[i]!
    while (child.children && child.children.length === 1 && child.children[0]!.children) {
      const only = child.children[0]!
      child = { ...only, name: `${child.name}/${only.name}` }
    }
    node.children[i] = child
    collapse(child)
  }
}

/** Lays the tree out as nested circles; leaf area follows lines of code. */
export function layout(tree: TreeDatum, size: number): PackNode {
  const root = hierarchy(tree)
    .sum((d) => (d.file !== undefined ? Math.max(d.loc ?? 1, 1) : 0))
    .sort((a, b) => (b.value ?? 0) - (a.value ?? 0))
  return pack<TreeDatum>()
    .size([size, size])
    .padding((d) => (d.depth === 0 ? 6 : 3))(root)
}
