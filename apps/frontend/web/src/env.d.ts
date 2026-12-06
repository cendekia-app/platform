/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_URL?: string;
  readonly VITE_APP_ENV?: "local" | "development" | "staging" | "production";
  readonly VITE_CLERK_PUBLISHABLE_KEY?: string;
  readonly VITE_APP_VERSION?: string;
  readonly VITE_API_MOCK?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
