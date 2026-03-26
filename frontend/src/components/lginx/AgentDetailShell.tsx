import { useState } from 'react'
import { AgentChatPanel } from '@/components/lginx-chat/AgentChatPanel'
import { AgentBundlePanel } from '@/components/lginx/AgentBundlePanel'
import { AgentSkillsPanel } from '@/components/lginx/AgentSkillsPanel'
import { AgentMCPPanel } from '@/components/lginx/AgentMCPPanel'
import { AgentSettingsPanel } from '@/components/lginx/AgentSettingsPanel'
import { AgentHistoryPanel } from '@/components/lginx/AgentHistoryPanel'
import { cn } from '@/lib/utils'
import {
  MessageSquare,
  FolderTree,
  Puzzle,
  Plug,
  Settings,
  History,
} from 'lucide-react'

export type AgentDetailSection =
  | 'chat'
  | 'files'
  | 'skills'
  | 'mcp'
  | 'settings'
  | 'history'

const NAV: { id: AgentDetailSection; label: string; icon: typeof MessageSquare }[] = [
  { id: 'chat', label: '对话', icon: MessageSquare },
  { id: 'files', label: '文件', icon: FolderTree },
  { id: 'skills', label: '技能', icon: Puzzle },
  { id: 'mcp', label: 'MCP', icon: Plug },
  { id: 'settings', label: '设置', icon: Settings },
  { id: 'history', label: '对话历史', icon: History },
]

interface AgentDetailShellProps {
  agentId: string
  agentName?: string
}

export function AgentDetailShell({ agentId, agentName }: AgentDetailShellProps) {
  const [section, setSection] = useState<AgentDetailSection>('chat')

  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      <header className="shrink-0 border-b border-border px-4 py-3">
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>Agents</span>
          <span className="opacity-50">/</span>
          <span className="font-medium text-foreground">{agentName || agentId.slice(0, 8)}</span>
          <span className="ml-1 rounded-md bg-emerald-500/15 px-2 py-0.5 text-xs text-emerald-700 dark:text-emerald-400">
            可用
          </span>
        </div>
      </header>
      <div className="flex min-h-0 flex-1">
        <nav className="flex w-44 shrink-0 flex-col gap-0.5 border-r border-border bg-muted/30 p-2">
          {NAV.map(({ id, label, icon: Icon }) => (
            <button
              key={id}
              type="button"
              onClick={() => setSection(id)}
              className={cn(
                'flex items-center gap-2 rounded-md px-2 py-2 text-left text-xs font-medium transition-colors',
                section === id
                  ? 'bg-primary/15 text-primary'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground'
              )}
            >
              <Icon className="h-4 w-4 shrink-0 opacity-80" />
              {label}
            </button>
          ))}
        </nav>
        <div className="min-h-0 min-w-0 flex-1 overflow-hidden">
          {section === 'chat' && (
            <AgentChatPanel agentId={agentId} agentName={agentName} />
          )}
          {section === 'files' && (
            <AgentBundlePanel agentId={agentId} agentName={agentName} />
          )}
          {section === 'skills' && (
            <AgentSkillsPanel agentId={agentId} agentName={agentName} />
          )}
          {section === 'mcp' && (
            <AgentMCPPanel agentId={agentId} agentName={agentName} />
          )}
          {section === 'settings' && (
            <AgentSettingsPanel agentId={agentId} agentName={agentName} />
          )}
          {section === 'history' && (
            <AgentHistoryPanel
              agentId={agentId}
              agentName={agentName}
              onOpenThread={() => setSection('chat')}
            />
          )}
        </div>
      </div>
    </div>
  )
}
