import { useCallback, useEffect, useMemo, useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import type { MarketSkill, Skill } from '@/types/lginx'
import {
  useSkillExplorerStore,
  type SkillKindFilter,
  type SkillMainTab,
} from '@/stores/skillExplorerStore'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Switch } from '@/components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { FolderInput, Loader2, RefreshCw, Settings2, Trash2 } from 'lucide-react'

function sourceBadgeLabel(source: Skill['source']): string {
  switch (source) {
    case 'local':
      return '内置'
    case 'market':
      return '市场'
    case 'git':
      return '本地'
    default:
      return source
  }
}

const KIND_OPTIONS: { id: SkillKindFilter; label: string }[] = [
  { id: 'all', label: '全部' },
  { id: 'local', label: '内置' },
  { id: 'market', label: '市场' },
  { id: 'git', label: '本地' },
]

export function SkillManagementMain() {
  const [skills, setSkills] = useState<Skill[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)
  const [installOpen, setInstallOpen] = useState(false)
  const [gitUrl, setGitUrl] = useState('')
  const [gitBranch, setGitBranch] = useState('')
  const [installing, setInstalling] = useState(false)
  const [marketItems, setMarketItems] = useState<MarketSkill[]>([])
  const [marketLoading, setMarketLoading] = useState(false)
  const [installingSlug, setInstallingSlug] = useState<string | null>(null)
  const [debouncedSearch, setDebouncedSearch] = useState('')

  const search = useSkillExplorerStore((s) => s.search)
  const setSearch = useSkillExplorerStore((s) => s.setSearch)
  const mainTab = useSkillExplorerStore((s) => s.mainTab)
  const setMainTab = useSkillExplorerStore((s) => s.setMainTab)
  const kindFilter = useSkillExplorerStore((s) => s.kindFilter)
  const setKindFilter = useSkillExplorerStore((s) => s.setKindFilter)

  useEffect(() => {
    const t = window.setTimeout(() => setDebouncedSearch(search), 350)
    return () => window.clearTimeout(t)
  }, [search])

  const load = useCallback(async () => {
    setErr(null)
    setLoading(true)
    try {
      const list = await lginxApi.listSkills({ includeDisabled: true })
      setSkills(Array.isArray(list) ? list : [])
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [])

  const loadMarket = useCallback(async () => {
    setMarketLoading(true)
    setErr(null)
    try {
      if (debouncedSearch.trim()) {
        const r = await lginxApi.searchMarketSkills(debouncedSearch.trim())
        setMarketItems(Array.isArray(r.results) ? r.results : [])
      } else {
        const r = await lginxApi.exploreMarketSkills({ limit: 30 })
        setMarketItems(Array.isArray(r.items) ? r.items : [])
      }
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
      setMarketItems([])
    } finally {
      setMarketLoading(false)
    }
  }, [debouncedSearch])

  useEffect(() => {
    void load()
  }, [load])

  useEffect(() => {
    if (mainTab !== 'market') return
    void loadMarket()
  }, [mainTab, loadMarket])

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    return skills.filter((s) => {
      if (kindFilter !== 'all' && s.source !== kindFilter) return false
      if (!q) return true
      return (
        s.name.toLowerCase().includes(q) ||
        (s.slug?.toLowerCase().includes(q) ?? false) ||
        s.description.toLowerCase().includes(q) ||
        (s.category ?? '').toLowerCase().includes(q)
      )
    })
  }, [skills, search, kindFilter])

  const onToggleEnabled = async (sk: Skill, enabled: boolean) => {
    const prev = skills
    setSkills((list) => list.map((x) => (x.id === sk.id ? { ...x, enabled } : x)))
    try {
      const ref = sk.slug ?? sk.name
      const updated = await lginxApi.setSkillEnabled(ref, enabled)
      setSkills((list) => list.map((x) => (x.id === sk.id ? updated : x)))
    } catch (e) {
      setSkills(prev)
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const onUninstall = async (sk: Skill) => {
    if (sk.source === 'local') return
    const ref = sk.slug ?? sk.name
    const prev = skills
    setSkills((list) => list.filter((x) => x.id !== sk.id))
    try {
      await lginxApi.uninstallSkill(ref)
      await load()
      if (mainTab === 'market') void loadMarket()
    } catch (e) {
      setSkills(prev)
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const handleInstallGit = async () => {
    const url = gitUrl.trim()
    if (!url) return
    setInstalling(true)
    setErr(null)
    try {
      await lginxApi.installSkillFromGit(url, gitBranch.trim() || undefined)
      setGitUrl('')
      setGitBranch('')
      setInstallOpen(false)
      await load()
      if (mainTab === 'market') void loadMarket()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setInstalling(false)
    }
  }

  const installFromMarket = async (m: MarketSkill) => {
    setInstallingSlug(m.slug)
    setErr(null)
    try {
      await lginxApi.installMarketSkill(m.slug, m.version || undefined)
      await load()
      await loadMarket()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setInstallingSlug(null)
    }
  }

  const onMainTabChange = (v: string) => {
    setMainTab(v as SkillMainTab)
    if (v === 'market') {
      setKindFilter('all')
    }
  }

  const refresh = () => {
    if (mainTab === 'market') void loadMarket()
    else void load()
  }

  const busy = mainTab === 'market' ? marketLoading : loading && skills.length === 0
  const emptyInstalled = !loading && filtered.length === 0
  const emptyMarket = !marketLoading && marketItems.length === 0

  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      <header className="shrink-0 border-b border-border px-4 py-3">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h1 className="text-lg font-semibold tracking-tight">技能</h1>
            <p className="text-sm text-muted-foreground">浏览和管理 AI 能力（对齐 ClawHub / ChatClaw）</p>
          </div>
          <div className="flex items-center gap-1">
            <Button size="icon" variant="ghost" className="h-8 w-8 text-muted-foreground" type="button" title="设置">
              <Settings2 className="h-4 w-4" />
            </Button>
            <Button
              size="icon"
              variant="ghost"
              className="h-8 w-8 text-muted-foreground"
              type="button"
              title="刷新"
              onClick={() => refresh()}
              disabled={mainTab === 'market' ? marketLoading : loading}
            >
              {(mainTab === 'market' ? marketLoading : loading) ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <RefreshCw className="h-4 w-4" />
              )}
            </Button>
            <Button
              size="icon"
              variant="ghost"
              className="h-8 w-8 text-muted-foreground"
              type="button"
              title="从 Git 安装"
              onClick={() => setInstallOpen(true)}
            >
              <FolderInput className="h-4 w-4" />
            </Button>
          </div>
        </div>

        <Tabs value={mainTab} onValueChange={onMainTabChange} className="mt-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <TabsList className="h-9">
              <TabsTrigger value="installed" className="text-sm">
                已安装
              </TabsTrigger>
              <TabsTrigger value="market" className="text-sm">
                市场
              </TabsTrigger>
            </TabsList>
            <Input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={mainTab === 'market' ? '搜索市场…' : '搜索技能…'}
              className="h-9 w-full max-w-xs text-sm"
            />
          </div>

          <TabsContent value="installed" className="mt-3 space-y-3 outline-none data-[state=inactive]:hidden">
            <div className="flex flex-wrap gap-2">
              {KIND_OPTIONS.map((opt) => (
                <Button
                  key={opt.id}
                  type="button"
                  size="sm"
                  variant={kindFilter === opt.id ? 'default' : 'outline'}
                  className="h-8 rounded-full text-xs"
                  onClick={() => setKindFilter(opt.id)}
                >
                  {opt.label}
                </Button>
              ))}
            </div>
          </TabsContent>
          <TabsContent value="market" className="mt-3 space-y-3 outline-none data-[state=inactive]:hidden">
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-dashed border-border bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
              <span>列表来自 ClawHub；安装后写入本地库（source=market）。也可通过 Git 安装。</span>
              <Button type="button" size="sm" variant="secondary" className="h-7 shrink-0" onClick={() => setInstallOpen(true)}>
                从 Git 安装
              </Button>
            </div>
          </TabsContent>
        </Tabs>
      </header>

      {err && (
        <div className="shrink-0 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-xs text-destructive">
          {err}
        </div>
      )}

      <ScrollArea className="min-h-0 flex-1">
        <div className="p-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {mainTab === 'installed' && (
            <>
              {busy ? (
                <div className="col-span-full flex justify-center py-16 text-sm text-muted-foreground">
                  <Loader2 className="h-5 w-5 animate-spin" />
                </div>
              ) : emptyInstalled ? (
                <div className="col-span-full text-center text-sm text-muted-foreground py-16">没有匹配的技能</div>
              ) : (
                filtered.map((sk) => (
                  <Card key={sk.id} className="relative flex flex-col overflow-hidden">
                    <CardHeader className="pb-2 pr-14">
                      <div className="flex items-start justify-between gap-2">
                        <CardTitle className="text-base leading-tight">{sk.name}</CardTitle>
                        <Badge variant="secondary" className="shrink-0 text-[10px] font-normal">
                          {sourceBadgeLabel(sk.source)}
                        </Badge>
                      </div>
                      <CardDescription className="line-clamp-3 text-xs leading-relaxed">
                        {sk.description || '—'}
                      </CardDescription>
                    </CardHeader>
                    <CardContent className="mt-auto flex items-end justify-between gap-2 pb-4">
                      <span className="text-[11px] text-muted-foreground tabular-nums">v{sk.version}</span>
                      <div className="absolute bottom-3 right-3 flex items-center gap-1">
                        {sk.source !== 'local' && (
                          <Button
                            type="button"
                            size="icon"
                            variant="ghost"
                            className="h-8 w-8 text-muted-foreground hover:text-destructive"
                            title="卸载"
                            onClick={() => void onUninstall(sk)}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        )}
                        <span className="sr-only">启用</span>
                        <Switch checked={sk.enabled} onCheckedChange={(v) => void onToggleEnabled(sk, v)} />
                      </div>
                    </CardContent>
                  </Card>
                ))
              )}
            </>
          )}

          {mainTab === 'market' && (
            <>
              {marketLoading && marketItems.length === 0 ? (
                <div className="col-span-full flex justify-center py-16 text-sm text-muted-foreground">
                  <Loader2 className="h-5 w-5 animate-spin" />
                </div>
              ) : emptyMarket ? (
                <div className="col-span-full text-center text-sm text-muted-foreground py-16">
                  暂无结果。可尝试其他关键词或稍后重试。
                </div>
              ) : (
                marketItems.map((m) => (
                  <Card key={m.slug} className="relative flex flex-col overflow-hidden">
                    <CardHeader className="pb-2">
                      <div className="flex items-start justify-between gap-2">
                        <CardTitle className="text-base leading-tight">{m.displayName || m.slug}</CardTitle>
                        {m.installed ? (
                          <Badge variant="secondary" className="shrink-0 text-[10px] font-normal">
                            已安装
                          </Badge>
                        ) : null}
                      </div>
                      <CardDescription className="line-clamp-3 text-xs leading-relaxed">{m.summary || '—'}</CardDescription>
                    </CardHeader>
                    <CardContent className="mt-auto flex items-end justify-between gap-2 pb-4">
                      <span className="text-[11px] text-muted-foreground tabular-nums">v{m.version || '—'}</span>
                      <Button
                        type="button"
                        size="sm"
                        className="h-8"
                        disabled={m.installed || installingSlug === m.slug}
                        onClick={() => void installFromMarket(m)}
                      >
                        {installingSlug === m.slug && <Loader2 className="mr-2 h-3 w-3 animate-spin" />}
                        {m.installed ? '已安装' : '安装'}
                      </Button>
                    </CardContent>
                  </Card>
                ))
              )}
            </>
          )}
        </div>
      </ScrollArea>

      <Dialog open={installOpen} onOpenChange={setInstallOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>从 Git 安装技能</DialogTitle>
          </DialogHeader>
          <div className="space-y-3 py-1">
            <div className="space-y-1">
              <Label htmlFor="git-url">仓库 URL</Label>
              <Input
                id="git-url"
                value={gitUrl}
                onChange={(e) => setGitUrl(e.target.value)}
                placeholder="https://github.com/org/skill-repo.git"
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="git-branch">分支（可选）</Label>
              <Input
                id="git-branch"
                value={gitBranch}
                onChange={(e) => setGitBranch(e.target.value)}
                placeholder="main"
              />
            </div>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setInstallOpen(false)}>
              取消
            </Button>
            <Button type="button" disabled={!gitUrl.trim() || installing} onClick={() => void handleInstallGit()}>
              {installing && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
              安装
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
