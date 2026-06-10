import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  clearScreen: false,
  build: {
    chunkSizeWarningLimit: 900,
  },
  server: {
    watch: {
      ignored: [
        '**/server/**',
        '**/dist/**',
        '**/docs/**',
        '**/.waylog/**',
      ],
    },
    allowedHosts: [
      'localhost',
      '127.0.0.1',
      'intern-energy-station-go-graduate.loca.lt',
    ],
  },
});
