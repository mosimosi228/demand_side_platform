/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_DSP_API_HOST?: string
  readonly VITE_PROJECT_NAME?: string
  readonly VITE_MANAGER_NAME?: string
  readonly VITE_MANAGER_TELEGRAM?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<object, object, unknown>
  export default component
}
