// Frontend configuration from environment variables (injected at build time)
// Vite requires env variables to be prefixed with VITE_ to be exposed to the client
// See: https://vitejs.dev/guide/env-and-mode.html#env-variables

export const config = {
  // Public Go proxy URL used by the browser-side download feature
  publicProxyURL: import.meta.env.VITE_PUBLIC_PROXY_URL || 'https://proxy.golang.org',
  // API base URL (relative by default, uses same origin)
  apiBaseURL: import.meta.env.VITE_API_BASE_URL || '',
}
