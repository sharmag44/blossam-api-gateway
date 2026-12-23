import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  build: {
    chunkSizeWarningLimit: 600,
    rollupOptions: {
      output: {
        manualChunks: {
          recharts: ['recharts'],
        },
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://127.0.0.1:9090',
      '/metrics': 'http://127.0.0.1:9090',
      '/healthz': 'http://127.0.0.1:9090',
      '/readyz': 'http://127.0.0.1:9090',
    },
  },
});
