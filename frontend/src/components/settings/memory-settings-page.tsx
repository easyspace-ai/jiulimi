import { useCallback, useEffect, useState } from 'react'
import ReactMarkdown from 'react-markdown'
import { Button } from '@/components/ui/button'
import { lginxApi } from '@/services/lginxApi'
import type { DeerMemoryPayload } from '@/types/deer-gateway'
import { SettingsSection } from './settings-section'

function memoryToMarkdown(m: DeerMemoryPayload): string {
  const lines: string[] = []
  lines.push(`## 概览`)
  lines.push(`- **最近更新**: ${m.lastUpdated || '—'}`)
  lines.push(`\n## 用户上下文`)
  lines.push(`### 工作上下文\n${m.user.workContext.summary || '_暂无_'}\n`)
  lines.push(`### 个人上下文\n${m.user.personalContext.summary || '_暂无_'}\n`)
  lines.push(`### Top of mind\n${m.user.topOfMind.summary || '_暂无_'}\n`)
  lines.push(`\n## 历史背景`)
  lines.push(`### 近月\n${m.history.recentMonths.summary || '_暂无_'}\n`)
  lines.push(`### 早期\n${m.history.earlierContext.summary || '_暂无_'}\n`)
  lines.push(`### 长期\n${m.history.longTermBackground.summary || '_暂无_'}\n`)
  lines.push(`\n## 事实 (${m.facts.length})`)
  if (m.facts.length === 0) {
    lines.push('_暂无事实条目_')
  } else {
    lines.push('| 类别 | 置信度 | 内容 | 来源 |')
    lines.push('| --- | --- | --- | --- |')
    for (const f of m.facts) {
      lines.push(`| ${f.category} | ${f.confidence} | ${f.content.replace(/\|/g, '\\|')} | ${f.source} |`)
    }
  }
  return lines.join('\n')
}

export function MemorySettingsPage() {
  const [memory, setMemory] = useState<DeerMemoryPayload | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = (await lginxApi.getDeerMemory()) as DeerMemoryPayload
      setMemory(data)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setMemory(null)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  return (
    <SettingsSection
      title="记忆"
      description="与 DeerFlow 一致，展示网关 GET /memory 返回的结构化记忆与事实（数据来自 lginx memory 模块）。"
    >
      <div className="mb-3 flex gap-2">
        <Button type="button" variant="outline" size="sm" onClick={() => void load()} disabled={loading}>
          刷新
        </Button>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          onClick={async () => {
            try {
              await lginxApi.postDeerMemoryReload()
              void load()
            } catch (e) {
              setError(e instanceof Error ? e.message : String(e))
            }
          }}
        >
          从磁盘重载
        </Button>
      </div>
      {loading ? (
        <p className="text-sm text-muted-foreground">加载中…</p>
      ) : error ? (
        <p className="text-sm text-destructive">错误: {error}</p>
      ) : !memory ? (
        <p className="text-sm text-muted-foreground">无数据</p>
      ) : (
        <div className="prose prose-sm dark:prose-invert max-w-none rounded-lg border p-4">
          <ReactMarkdown>{memoryToMarkdown(memory)}</ReactMarkdown>
        </div>
      )}
    </SettingsSection>
  )
}
