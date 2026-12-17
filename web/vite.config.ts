import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [react()],
  // Beim Entwickeln läuft die Oberfläche auf 5173 und reicht /api an das Go-Programm weiter
  server: { proxy: { '/api': 'http://127.0.0.1:8080' } },
});
