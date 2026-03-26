import { useCallback, useEffect, useState } from 'react'
import { Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { lginxApi } from '@/services/lginxApi'
import type { DeerMCPConfigPayload } from '@/types/deer-gateway'
import { SettingsSection } from './settings-section'
import { toast } from 'sonner'

export function ToolSettingsPage() {
  const [config, setConfig] = useState<DeerMCPConfigPayload | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [saving, setSaving] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = (await lginxApi.getDeerMCPConfig()) as DeerMCPConfigPayload
      setConfig(data?.mcp_servers ? data : { mcp_servers: {} })
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setConfig(null)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const toggleServer = async (name: string, enabled: boolean) => {
    if (!config?.mcp_servers?.[name]) return
    setSaving(name)
    const next: DeerMCPConfigPayload = {
      mcp_servers: {
        ...config.mcp_servers,
        [name]: { ...config.mcp_servers[name], enabled },
      },
    }
    try {
      await lginxApi.putDeerMCPConfig(next)
      setConfig(next)
      toast.success(`已更新 MCP：${name}`)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : '保存失败')
    } finally {
      setSaving(null)
    }
  }

  return (
    <SettingsSection
      title="工具（MCP）"
      description="与 DeerFlow「工具」页一致：列出服务端 MCP 配置。修改启用状态会写入网关 TOML；完整运行时重载需重启网关。"
    >
      <div className="mb-3 flex flex-wrap gap-2">
        <Button type="button" variant="outline" size="sm" onClick={() => void load()} disabled={loading}>
          刷新
        </Button>
        <Button
          type="button"
          variant="secondary"
          size="sm"
          onClick={async () => {
            try {
              await lginxApi.postDeerMCPReload()
              toast.message('已请求 MCP 重载', {
                description: '若未生效，请重启 lginx gateway。',
              })
            } catch (e) {
              toast.error(e instanceof Error ? e.message : '请求失败')
            }
          }}
        >
          重载 MCP（提示）
        </Button>
      </div>
      {loading ? (
        <div className="flex items-center gap-2 text-sm text-muted-foreground">
          <Loader2 className="h-4 w-4 animate-spin" />
          加载中…
        </div>
      ) : error ? (
        <p className="text-sm text-destructive">错误: {error}</p>
      ) : !config || Object.keys(config.mcp_servers).length === 0 ? (
        <p className="text-sm text-muted-foreground">
          当前无 MCP 服务器。可在服务端配置 TOML 或使用 PUT /mcp/config 添加。
        </p>
      ) : (
        <div className="flex flex-col gap-4">
          {Object.entries(config.mcp_servers).map(([name, srv]) => (
            <Card key={name}>
              <CardHeader className="pb-2">
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <CardTitle className="text-base">{name}</CardTitle>
                    <CardDescription className="line-clamp-3 mt-1">
                      {srv.description || '—'}
                    </CardDescription>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    {saving === name ? <Loader2 className="h-4 w-4 animate-spin" /> : null}
                    <Switch
                      checked={srv.enabled}
                      onCheckedChange={(c) => void toggleServer(name, c)}
                      disabled={saving === name}
                    />
                  </div>
                </div>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground space-y-1">
                <div>传输: {srv.type || 'stdio'}</div>
                {srv.command ? <div>命令: {srv.command}</div> : null}
                {srv.url ? <div>URL: {srv.url}</div> : null}
                {srv.args?.length ? <div>参数: {srv.args.join(' ')}</div> : null}
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </SettingsSection>
  )
}
