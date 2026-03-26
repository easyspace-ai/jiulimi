import { useCallback, useEffect, useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import type { Agent, AgentSkill, Skill } from '@/types/lginx'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Loader2, Plus, Trash2 } from 'lucide-react'

interface AgentSkillsPanelProps {
  agentId: string
  agentName?: string
}

export function AgentSkillsPanel({ agentId, agentName }: AgentSkillsPanelProps) {
  const [agent, setAgent] = useState<Agent | null>(null)
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)
  const [addOpen, setAddOpen] = useState(false)
  const [lib, setLib] = useState<Skill[]>([])
  const [libLoading, setLibLoading] = useState(false)
  const [adding, setAdding] = useState<string | null>(null)

  const load = useCallback(async () => {
    setErr(null)
    setLoading(true)
    try {
      const a = await lginxApi.getAgent(agentId)
      setAgent(a)
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [agentId])

  useEffect(() => {
    void load()
  }, [load])

  const loadLib = async () => {
    setLibLoading(true)
    try {
      const list = await lginxApi.listSkills({ includeDisabled: true })
      setLib(Array.isArray(list) ? list : [])
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLibLoading(false)
    }
  }

  useEffect(() => {
    if (addOpen) void loadLib()
  }, [addOpen])

  const attachedIds = new Set((agent?.skills ?? []).map((s) => s.skill_lib_id).filter(Boolean))

  const handleAdd = async (skillLibId: string) => {
    setAdding(skillLibId)
    setErr(null)
    try {
      await lginxApi.addSkillToAgent(agentId, skillLibId)
      setAddOpen(false)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setAdding(null)
    }
  }

  const handleRemove = async (sk: AgentSkill) => {
    if (!confirm(`移除技能「${sk.name}」？`)) return
    setErr(null)
    try {
      await lginxApi.removeSkillFromAgent(agentId, sk.id)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const skills = agent?.skills ?? []

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 items-center justify-between border-b border-border px-4 py-2">
        <span className="text-sm text-muted-foreground">
          Agent 技能{agentName ? ` · ${agentName}` : ''}
        </span>
        <Button size="sm" variant="outline" className="h-8" onClick={() => setAddOpen(true)}>
          <Plus className="h-4 w-4 mr-1" />
          从库添加
        </Button>
      </div>
      {err && (
        <div className="shrink-0 border-b border-border px-4 py-2 text-xs text-destructive">{err}</div>
      )}
      <ScrollArea className="flex-1">
        <div className="space-y-2 p-4">
          {loading ? (
            <div className="flex justify-center py-12 text-muted-foreground">
              <Loader2 className="h-6 w-6 animate-spin" />
            </div>
          ) : skills.length === 0 ? (
            <p className="text-sm text-muted-foreground">暂无绑定技能，点击「从库添加」。</p>
          ) : (
            skills.map((s) => (
              <div
                key={s.id}
                className="flex items-start justify-between gap-3 rounded-md border border-border bg-card px-3 py-2"
              >
                <div className="min-w-0">
                  <div className="font-medium text-sm">{s.name}</div>
                  <div className="text-xs text-muted-foreground line-clamp-2">{s.description}</div>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="h-8 w-8 shrink-0 text-destructive"
                  title="移除"
                  onClick={() => void handleRemove(s)}
                >
                  <Trash2 className="h-4 w-4" />
                </Button>
              </div>
            ))
          )}
        </div>
      </ScrollArea>

      <Dialog open={addOpen} onOpenChange={setAddOpen}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>选择技能库条目</DialogTitle>
          </DialogHeader>
          <ScrollArea className="max-h-[50vh]">
            <div className="space-y-1 pr-3">
              {libLoading ? (
                <div className="flex justify-center py-8">
                  <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
                </div>
              ) : (
                lib
                  .filter((x) => !attachedIds.has(x.id))
                  .map((x) => (
                    <div
                      key={x.id}
                      className="flex items-center justify-between gap-2 rounded border border-border px-2 py-2"
                    >
                      <div className="min-w-0">
                        <div className="text-sm font-medium truncate">{x.name}</div>
                        <div className="text-xs text-muted-foreground line-clamp-1">{x.description}</div>
                      </div>
                      <Button
                        size="sm"
                        disabled={adding === x.id}
                        onClick={() => void handleAdd(x.id)}
                      >
                        {adding === x.id ? <Loader2 className="h-4 w-4 animate-spin" /> : '添加'}
                      </Button>
                    </div>
                  ))
              )}
            </div>
          </ScrollArea>
          <DialogFooter>
            <Button variant="outline" onClick={() => setAddOpen(false)}>
              关闭
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
