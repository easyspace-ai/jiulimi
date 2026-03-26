import { SettingsSection } from './settings-section'

export function SkillSettingsPage() {
  return (
    <SettingsSection
      title="技能"
      description="DeerFlow 在设置里集中管理技能。本应用中请在侧栏「技能」相关入口使用技能库（Git / 市场安装等）。"
    >
      <p className="text-sm text-muted-foreground">
        技能列表与安装已集成在 Lginx 工作区组件中，无需在此重复配置路径。
      </p>
    </SettingsSection>
  )
}
