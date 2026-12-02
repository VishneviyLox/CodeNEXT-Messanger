import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'

// https://vite.dev
export default defineConfig({
  plugins: [react()],
  server: {
    allowedHosts: [
      '79dybj-2a02-2698-202a-291a-f1fa-c2eb-c6b6-1ffa.a.2na.am',
      // '.a.2na.am',
    ],
    proxy: {
      '/api': {
        target: process.env.VITE_API_URL || 'http://localhost:8080',
        changeOrigin: true,
        headers: {
          Origin: process.env.VITE_API_URL || 'http://localhost:8080',
        },
      },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.{test,spec}.{ts,tsx}'],
    css: false,
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      include: ['src/**/*.{ts,tsx}'],
      exclude: [
        'src/**/*.test.{ts,tsx}',
        'src/test/**',
        'src/**/*.d.ts',
        'src/main.tsx',
        'src/Frontend/main.tsx',
        'src/Backend/**',
      ],
    },
  },
})
