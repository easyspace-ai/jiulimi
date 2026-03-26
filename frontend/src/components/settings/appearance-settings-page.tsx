import { Moon, Sun } from 'lucide-react'
import { useAppStore } from '@/stores'
import { cn } from '@/lib/utils'
import { SettingsSection } from './settings-section'

function ThemeCard({
  label,
  description,
  active,
  icon: Icon,
  onSelect,
}: {
  label: string
  description: string
  active: boolean
  icon: React.ComponentType<{ className?: string }>
  onSelect: () => void
}) {
  return (
    <button
      type="button"
      onClick={onSelect}
      className={cn(
        'flex flex-col items-start gap-2 rounded-lg border p-4 text-left text-sm transition-colors',
        active
          ? 'border-primary bg-primary/10 shadow-sm'
          : 'border-border hover:bg-muted/50',
      )}
    >
      <Icon className="h-5 w-5 text-muted-foreground" />
      <div className="font-medium">{label}</div>
      <div className="text-xs text-muted-foreground">{description}</div>
    </button>
  )
}

export function AppearanceSettingsPage() {
  const { isDarkMode, toggleTheme, theme, setTheme } = useAppStore()

  return (
    <div className="space-y-8">
      <SettingsSection
        title="主题模式"
        description="与 DeerFlow「外观」一致：浅色 / 深色（对齐本应用顶栏主题切换）。"
      >
        <div className="grid gap-3 sm:grid-cols-2">
          <ThemeCard
            label="浅色"
            description="明亮背景"
            icon={Sun}
            active={!isDarkMode}
            onSelect={() => {
              if (isDarkMode) toggleTheme()
            }}
          />
          <ThemeCard
            label="深色"
            description="暗色背景"
            icon={Moon}
            active={isDarkMode}
            onSelect={() => {
              if (!isDarkMode) toggleTheme()
            }}
          />
        </div>
      </SettingsSection>

      <SettingsSection
        title="配色主题"
        description="Obsidian / Nord / Solarized 等全局配色。"
      >
        <div className="flex flex-wrap gap-2">
          {(['obsidian', 'nord', 'solarized'] as const).map((k) => (
            <button
              key={k}
              type="button"
              onClick={() => setTheme(k)}
              className={cn(
                'rounded-md border px-3 py-1.5 text-sm capitalize',
                theme === k
                  ? 'border-primary bg-primary/10'
                  : 'border-border hover:bg-muted/50',
              )}
            >
              {k}
              {theme === k ? ' · 当前' : ''}
            </button>
          ))}
        </div>
      </SettingsSection>
    </div>
  )
}
