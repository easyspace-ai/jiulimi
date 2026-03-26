import { useCallback, useEffect, useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import type { Agent, MCPServerConfig } from '@/types/lginx'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Textarea } from '@/components/ui/textarea'
import { Loader2, Save } from 'lucide-react'

interface AgentMCPPanelProps {
  agentId: string
  agentName?: string
}

export function AgentMCPPanel({ agentId, agentName }: AgentMCPPanelProps) {
  const [agent, setAgent] = useState<Agent | null>(null)
  const [text, setText] = useState('[]')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  const load = useCallback(async () => {
    setErr(null)
    setLoading(true)
    try {
      const a = await lginxApi.getAgent(agentId)
      setAgent(a)
      setText(JSON.stringify(a.mcp_servers ?? [], null, 2))
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [agentId])

  useEffect(() => {
    void load()
  }, [load])

  const handleSave = async () => {
    let parsed: MCPServerConfig[]
    try {
      parsed = JSON.parse(text) as MCPServerConfig[]
      if (!Array.isArray(parsed)) throw new Error('必须是 JSON 数组')
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'JSON 无效')
      return
    }
    setSaving(true)
    setErr(null)
    try {
      await lginxApi.updateAgent(agentId, { mcp_servers: parsed })
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setSaving(false)
    }
  }

  if (loading && !agent) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        <Loader2 className="h-6 w-6 animate-spin" />
      </div>
    )
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 items-center justify-between border-b border-border px-4 py-2">
        <span className="text-sm text-muted-foreground">
          MCP 配置（JSON 数组）{agentName ? ` · ${agentName}` : ''}
        </span>
        <Button size="sm" className="h-8" disabled={saving} onClick={() => void handleSave()}>
          {saving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4 mr-1" />}
          保存
        </Button>
      </div>
      {err && (
        <div className="shrink-0 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-xs text-destructive">
          {err}
        </div>
      )}
      <ScrollArea className="flex-1">
        <Textarea
          className="min-h-[420px] resize-none border-0 font-mono text-xs focus-visible:ring-0 rounded-none"
          value={text}
          onChange={(e) => setText(e.target.value)}
          spellCheck={false}
        />
      </ScrollArea>
    </div>
  )
}
