import { useEffect } from 'react'
import { Layout } from './components/Layout/Layout'
import { CommandPalette } from './components/CommandPalette/CommandPalette'
import { ContextMenuProvider } from './components/ContextMenu/ContextMenuProvider'
import { PluginSystemProvider } from './components/Plugins/PluginSystemIntegration'
import { Toaster } from '@/components/ui/sonner'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'

function App() {
  useEffect(() => {
    void useProjectWorkspaceStore.getState().hydrate()
  }, [])

  return (
    <PluginSystemProvider>
      <ContextMenuProvider>
        <div className="w-full h-full bg-background text-foreground overflow-hidden">
          <Layout />
          <CommandPalette />
          <Toaster richColors position="top-center" />
        </div>
      </ContextMenuProvider>
    </PluginSystemProvider>
  )
}

export default App