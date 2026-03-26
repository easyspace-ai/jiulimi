import ReactMarkdown from 'react-markdown'
import { SettingsSection } from './settings-section'

const aboutMd = `
## lginx

与 **DeerFlow** 兼容的网关与 Obsidian 式前端工作区。

- 线程与消息：\`/api/v1\`
- Deer 形路由：\`/api\`（models、memory、mcp、uploads、artifacts 等）

详细对齐项见仓库内 \`docs/DEER_ALIGNMENT_CHECKLIST.md\`。
`

export function AboutSettingsPage() {
  return (
    <SettingsSection title="关于" description="项目说明">
      <div className="prose prose-sm dark:prose-invert max-w-none">
        <ReactMarkdown>{aboutMd}</ReactMarkdown>
      </div>
    </SettingsSection>
  )
}
