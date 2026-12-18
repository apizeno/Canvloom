import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import './index.css'
import App from './App'
import { Q7ProductionHarness } from './features/motion/Q7ProductionHarness'

const isQ7Harness =
  typeof window !== 'undefined' &&
  new URLSearchParams(window.location.search).get('__q7_harness') === '1'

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

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      {isQ7Harness ? <Q7ProductionHarness /> : <App />}
    </QueryClientProvider>
  </StrictMode>,
)
