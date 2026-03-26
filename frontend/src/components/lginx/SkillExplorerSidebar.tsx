import { useSkillExplorerStore } from '@/stores/skillExplorerStore'

/** 窄侧栏：与主区 ChatClaw 风格一致，筛选与搜索集中在右侧主内容区 */
export function SkillExplorerSidebar() {
  const mainTab = useSkillExplorerStore((s) => s.mainTab)

  return (
    <div className="flex h-full flex-col gap-2 p-3 text-xs text-muted-foreground">
      <p className="leading-relaxed">
        当前视图：
        <span className="ml-1 font-medium text-foreground">
          {mainTab === 'installed' ? '已安装' : '市场'}
        </span>
      </p>
      <p className="leading-relaxed">搜索、来源筛选与开关请在中间主区域操作。</p>
    </div>
  )
}
