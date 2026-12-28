// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/vite.config.ts
// PURPOSE: Unified Vite 8 + TailwindCSS v4 Rust Plugin + Proxy + Vitest Config
// ==============================================================================
//
// 📚 DAY 58 EVOLUTION — ZERO-POSTCSS RUST OXIDE TAILWIND PIPELINE:
//    In Tailwind v3, Vite invoked PostCSS (`postcss.config.js`) + slow JS AST parsing.
//    With `@tailwindcss/vite` (Tailwind v4), CSS tokenization & utility tree-shaking
//    compile inside Vite's plugin hook natively—scanning ONLY classes used across TSX
//    files and outputting a razor-small static CSS stylesheet with instant HMR!
// ==============================================================================

import { fileURLToPath, URL } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [
    // Official TailwindCSS v4 Vite compiler (replaces legacy postcss.config.js):
    tailwindcss(),
    // React 19 automatic JSX runtime + Fast Refresh HMR:
    react(),
  ],
  resolve: {
    // Clean `@/` path alias matching `tsconfig.app.json`:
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
        target: process.env.VITE_PROXY_GATEWAY_URL ?? 'http://127.0.0.1:8080',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/gateway/, ''),
      },
      '/api/fraud': {
        target: process.env.VITE_PROXY_FRAUD_URL ?? 'http://127.0.0.1:8090',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/fraud/, ''),
      },
      '/ws': {
        target: process.env.VITE_PROXY_WS_URL ?? 'ws://127.0.0.1:8080',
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
    rolldownOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('node_modules/react-dom') || id.includes('node_modules/react/')) {
            return 'react-vendor';
          }
          if (id.includes('node_modules/echarts')) {
            return 'echarts-vendor';
          }
          if (id.includes('node_modules/zrender')) {
            return 'zrender-vendor';
          }
          if (id.includes('node_modules/@radix-ui') || id.includes('node_modules/lucide-react')) {
            return 'ui-vendor';
          }
          return undefined;
        },
      },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./tests/setup.ts'],
    css: true,
    testTimeout: 15000,
    include: ['tests/**/*.test.{ts,tsx}'],
  },
});
