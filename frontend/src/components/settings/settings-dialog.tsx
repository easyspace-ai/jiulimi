import { useEffect, useMemo, useState } from 'react'
import {
  Bell,
  Brain,
  Box,
  Info,
  Palette,
  Sparkles,
  Wrench,
} from 'lucide-react'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { AboutSettingsPage } from './about-settings-page'
import { AppearanceSettingsPage } from './appearance-settings-page'
import { MemorySettingsPage } from './memory-settings-page'
import { ModelsSettingsPage } from './models-settings-page'
import { NotificationSettingsPage } from './notification-settings-page'
import { SkillSettingsPage } from './skill-settings-page'
import { ToolSettingsPage } from './tool-settings-page'

export type SettingsSectionId =
  | 'appearance'
  | 'notification'
  | 'memory'
  | 'models'
  | 'tools'
  | 'skills'
  | 'about'

export type SettingsDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  defaultSection?: SettingsSectionId
}

export function SettingsDialog({ open, onOpenChange, defaultSection = 'appearance' }: SettingsDialogProps) {
  const [active, setActive] = useState<SettingsSectionId>(defaultSection)

  useEffect(() => {
    if (open) {
      setActive(defaultSection)
    }
  }, [open, defaultSection])

  const sections = useMemo(
    () =>
      [
        { id: 'appearance' as const, label: '外观', icon: Palette },
        { id: 'notification' as const, label: '通知', icon: Bell },
        { id: 'memory' as const, label: '记忆', icon: Brain },
        { id: 'models' as const, label: '模型管理', icon: Box },
        { id: 'tools' as const, label: '工具（MCP）', icon: Wrench },
        { id: 'skills' as const, label: '技能', icon: Sparkles },
        { id: 'about' as const, label: '关于', icon: Info },
      ] as const,
    [],
  )

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="flex h-[75vh] max-h-[calc(100vh-2rem)] flex-col gap-0 p-0 sm:max-w-5xl md:max-w-6xl"
        aria-describedby={undefined}
      >
        <DialogHeader className="space-y-1 border-b px-6 py-4">
          <DialogTitle>设置</DialogTitle>
          <DialogDescription>
            对齐 DeerFlow 配置弹窗结构：外观、记忆、模型、MCP 等。
          </DialogDescription>
        </DialogHeader>
        <div className="grid min-h-0 flex-1 gap-0 md:grid-cols-[220px_1fr]">
          <nav className="min-h-0 overflow-y-auto border-b md:border-b-0 md:border-r p-2 bg-muted/30">
            <ul className="space-y-1 pr-1">
              {sections.map(({ id, label, icon: Icon }) => {
                const isActive = active === id
                return (
                  <li key={id}>
                    <button
                      type="button"
                      onClick={() => setActive(id)}
                      className={cn(
                        'flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                        isActive
                          ? 'bg-primary text-primary-foreground shadow-sm'
                          : 'text-muted-foreground hover:bg-muted hover:text-foreground',
                      )}
                    >
                      <Icon className="h-4 w-4 shrink-0" />
                      <span>{label}</span>
                    </button>
                  </li>
                )
              })}
            </ul>
          </nav>
          <ScrollArea className="h-full min-h-[50vh] md:min-h-0">
            <div className="space-y-8 p-6">
              {active === 'appearance' && <AppearanceSettingsPage />}
              {active === 'notification' && <NotificationSettingsPage />}
              {active === 'memory' && <MemorySettingsPage />}
              {active === 'models' && <ModelsSettingsPage />}
              {active === 'tools' && <ToolSettingsPage />}
              {active === 'skills' && <SkillSettingsPage />}
              {active === 'about' && <AboutSettingsPage />}
            </div>
          </ScrollArea>
        </div>
      </DialogContent>
    </Dialog>
  )
}
