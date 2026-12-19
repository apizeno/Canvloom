import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import './index.css'
import App from './App'

// Expose build-time version metadata for diagnostics and UI inspection.
;(window as unknown as Record<string, unknown>).__CANVLOOM_BUILD__ = {
  version: __CANVLOOM_VERSION__,
  commit: __CANVLOOM_COMMIT__,
  channel: __CANVLOOM_BUILD_CHANNEL__,
}

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
})

const root = createRoot(document.getElementById('root')!)

function renderApp() {
  root.render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <App />
      </QueryClientProvider>
    </StrictMode>,
  )
}

// P1-07: Compile-time dead-code elimination ensures normal release builds NEVER bundle
// Q7ProductionHarness or expose window.__Q7_PROD_HARNESS__.
if (
  import.meta.env.VITE_ENABLE_Q7_HARNESS === 'true' &&
  typeof window !== 'undefined' &&
  new URLSearchParams(window.location.search).get('__q7_harness') === '1'
) {
  void import('./features/motion/Q7ProductionHarness').then(
    ({ Q7ProductionHarness }) => {
      root.render(
        <StrictMode>
          <QueryClientProvider client={queryClient}>
            <Q7ProductionHarness />
          </QueryClientProvider>
        </StrictMode>,
      )
    },
  )
} else {
  renderApp()
}
