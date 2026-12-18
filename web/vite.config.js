import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '..', '')

  if (!env.ADMIN_TOKEN) {
    throw new Error('ADMIN_TOKEN is missing from the project root .env file')
  }

  return {
    plugins: [react()],

    envDir: '..',

    build: {
      rolldownOptions: {
        output: {
          codeSplitting: {
            groups: [
              {
                name: 'charts',
                test: /node_modules[\\/](recharts|d3-[^\\/]+|victory-vendor)[\\/]/,
                priority: 20,
                maxSize: 450000,
              },
            ],
          },
        },
      },
    },

    server: {
      host: 'localhost',
      port: 5173,

      proxy: {
        '/prometheus-health': {
          target: 'http://localhost:9090',
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/prometheus-health/, ''),
        },

        '/grafana-health': {
          target: 'http://localhost:3000',
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/grafana-health/, ''),
        },

        '/prometheus': {
          target: 'http://localhost:9090',
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/prometheus/, ''),
        },

        '/admin': {
          target: 'http://localhost:8080',
          changeOrigin: true,
          headers: {
            'X-Admin-Token': env.ADMIN_TOKEN,
          },
        },
      },
    },
  }
})