/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_LGINX_API_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
