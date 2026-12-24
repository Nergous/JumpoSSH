import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

// The build lands in frontend/dist, which main.go embeds into the executable.
// base './' keeps asset URLs relative: Wails serves the files from its own origin.
export default defineConfig({
  plugins: [vue()],
  base: './',
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 800,
  },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.ts'],
    setupFiles: ['src/testSetup.ts'],
    // Tests see style sheets as empty files, except the colour tokens: styles/themes.test.ts reads them.
    css: { include: /styles[\\/](themes|base)\.css/ },
  },
})
