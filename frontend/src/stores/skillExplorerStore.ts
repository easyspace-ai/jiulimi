import { create } from 'zustand'

export type SkillMainTab = 'installed' | 'market'

/** Sub-filter; maps to Skill.source — `all` means no filter */
export type SkillKindFilter = 'all' | 'local' | 'market' | 'git'

interface SkillExplorerState {
  search: string
  /** Legacy: granular source; sub-filters below take precedence when set */
  source: string
  mainTab: SkillMainTab
  kindFilter: SkillKindFilter
  setSearch: (q: string) => void
  setSource: (s: string) => void
  setMainTab: (t: SkillMainTab) => void
  setKindFilter: (k: SkillKindFilter) => void
}

export const useSkillExplorerStore = create<SkillExplorerState>((set) => ({
  search: '',
  source: '',
  mainTab: 'installed',
  kindFilter: 'all',
  setSearch: (search) => set({ search }),
  setSource: (source) => set({ source }),
  setMainTab: (mainTab) => set({ mainTab }),
  setKindFilter: (kindFilter) => set({ kindFilter }),
}))
