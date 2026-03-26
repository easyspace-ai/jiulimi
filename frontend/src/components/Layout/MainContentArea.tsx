import { useAppStore } from '@/stores'
import { useAgentWorkspaceStore } from '@/stores/agentWorkspaceStore'
import { EnhancedMainEditor } from './EnhancedMainEditor'
import { SkillManagementMain } from '@/components/lginx/SkillManagementMain'
import { AgentDetailShell } from '@/components/lginx/AgentDetailShell'
import { StandaloneChatPanel } from '@/components/lginx-chat/StandaloneChatPanel'
import { Bot } from 'lucide-react'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'
import { ProjectDashboard } from '@/components/projects/ProjectDashboard'
import { ProjectDocumentEditor } from '@/components/projects/ProjectDocumentEditor'

export function MainContentArea() {
  const leftActivePanel = useAppStore((s) => s.leftActivePanel)
  const selectedAgentId = useAgentWorkspaceStore((s) => s.selectedAgentId)
  const selectedAgentName = useAgentWorkspaceStore((s) => s.selectedAgentName)
  const activeProjectId = useProjectWorkspaceStore((s) => s.activeProjectId)

  if (leftActivePanel === 'projects') {
    if (!activeProjectId) {
      return <ProjectDashboard />
    }
    return <ProjectDocumentEditor projectId={activeProjectId} />
  }

  if (leftActivePanel === 'skills') {
    return <SkillManagementMain />
  }

  if (leftActivePanel === 'chat') {
    return <StandaloneChatPanel />
  }

  if (leftActivePanel === 'agents') {
    if (!selectedAgentId) {
      return (
        <div className="flex h-full flex-col items-center justify-center gap-2 bg-background text-muted-foreground">
          <Bot className="h-10 w-10 opacity-40" />
          <p className="text-sm">从左侧选择一个 Agent 开始对话</p>
        </div>
      )
    }
    return (
      <AgentDetailShell agentId={selectedAgentId} agentName={selectedAgentName ?? undefined} />
    )
  }

  return <EnhancedMainEditor />
}
