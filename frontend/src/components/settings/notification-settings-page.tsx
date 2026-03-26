import { SettingsSection } from './settings-section'

export function NotificationSettingsPage() {
  return (
    <SettingsSection
      title="通知"
      description="DeerFlow 中的通知偏好。ReNote / lginx 侧尚未接入浏览器或桌面通知，后续可与网关事件联动。"
    >
      <p className="text-sm text-muted-foreground">暂无可用选项。</p>
    </SettingsSection>
  )
}
