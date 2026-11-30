// card: B11
export type WorkRecord = {
  id: string; kind: string; kind_label: string; color: string; state: string; priority: string | null; release: string
  owner_source: Record<string, string>; priority_by: 'owner' | 'agent'; release_by: 'owner' | 'agent'; repeats: number
  text: string; due: string | null; release_passed: string | null; by: string | null; topic: string; for: string
}
export type WorkGroup = { key: string; label: string; records: WorkRecord[] }
export type WorkView = {
  schema: string
  counts: { total: number; redecide: number; for_architect: number; for_owner: number; per_priority: Record<string, number> }
  top: WorkRecord[]
  groups: WorkGroup[]
  empty: string | null
  newest_tag: string | null
  release_error: string | null
}
export type WorkState = { view: WorkView | null; error: string; updatedAt: string; releaseOnly: boolean }

declare module 'claude-code' {
  interface PluginState {
    worklist: { state: Shaped<WorkState>; open: Shaped<string[]> }
  }
}
