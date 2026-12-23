// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/vite.config.ts
// PURPOSE: Unified Vite 8 Dev/Build Configuration + Vitest JSDOM Harness
// ==============================================================================
//
// 📚 COMPUTER SCIENCE PRIMER — WHY VITE INSTEAD OF LEGACY BUNDLERS (WEBPACK)?
//
// 1. COLD-START ARCHITECTURE (`Bundleless Native ESM`):
//    Traditional bundlers (Webpack 4/5) crawl EVERY file in your dependency graph
//    and bundle them into one monolithic JS file BEFORE serving the first byte
//    on `localhost`. In large dashboards, dev startup degrades to 15–45 seconds.
//    Vite flips this completely:
//      - Dependencies (`react`, `react-dom`) are pre-bundled once via native-speed
//        Bundlers (Rolldown/esbuild) into `.vite/deps/` cache.
//      - Application source (`src/App.tsx`) is served on-demand over native browser
//        ES Modules (`<script type="module" src="/src/main.tsx">`). Only files the
//        active route imports get compiled — giving sub-second cold boot!
//
// 2. HOT MODULE REPLACEMENT (`HMR`):
//    When you edit a TSX component or CSS token, Vite invalidates only that graph
//    edge over its internal WebSocket channel and hot-swaps the component module
//    without discarding live React state in sibling components.
//
// 3. ORIGIN PROXYING (`server.proxy` — Eliminating Dev CORS Friction):
//    Browsers enforce Same-Origin Policy (`:5173 != :8080 != :8090`). Configuring
//    `/api/gateway`, `/api/fraud`, and `/ws` proxies here keeps Day 59–64 backend
//    wiring identical to production Ingress routing (`/api/*`) cleanly.
// ==============================================================================

import { fileURLToPath, URL } from 'node:url';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [
    // Enables React 19 JSX automatic runtime (`react/jsx-runtime`) + Fast Refresh HMR:
    react(),
  ],
  resolve: {
    // Clean `@/` path alias matching `tsconfig.app.json` (`@/components/...`) so imports
    // never rot into `../../../../components/...` spaghetti across nested routes:
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: false,
    // Same-origin development proxies aligning Phase 5 UI (:5173) with Go Gateway (:8080)
    // and Python Fraud-ML (:8090) starting Days 59–64:
    proxy: {
      '/api/gateway': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/gateway/, ''),
      },
      '/api/fraud': {
        target: 'http://127.0.0.1:8090',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/fraud/, ''),
      },
      '/ws': {
        target: 'ws://127.0.0.1:8080',
        ws: true,
      },
    },
  },
  preview: {
    host: '127.0.0.1',
    port: 4173,
  },
  build: {
    target: 'es2023',
    sourcemap: true,
    // Split stable React framework vendor chunk from fast-changing app code for browser caching:
    rolldownOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('node_modules/react-dom') || id.includes('node_modules/react/')) {
            return 'react-vendor';
          }
          return undefined;
        },
      },
    },
  },
  test: {
    // JSDOM simulates a browser Window/Document/DOM tree cleanly inside Node.js so
    // React 19 Virtual DOM reconciliation & accessibility queries run in CI without Chrome:
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./tests/setup.ts'],
    css: true,
    include: ['tests/**/*.test.{ts,tsx}'],
  },
});
