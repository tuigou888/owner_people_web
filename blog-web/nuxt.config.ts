import { fileURLToPath } from 'node:url'

export default defineNuxtConfig({
  compatibilityDate: '2026-01-01',
  devtools: { enabled: false },
  css: ['~/assets/css/main.css', '~/assets/css/docs.css'],
  // 仅服务端使用：容器内走服务名，本地默认 8080。不进入客户端运行时配置，
  // 避免把部署地址写进页面源码；浏览器端一律用同源相对路径请求 /api。
  runtimeConfig: {
    apiBase: process.env.NUXT_API_BASE || 'http://localhost:8080',
  },
  // 本地开发时把浏览器的 /api 请求代理到后端；生产由网关同源转发
  nitro: {
    // 文档源位于仓库根目录 docs/，作为服务端资源打包进产物，接口通过 assets:docs 读取
    serverAssets: [
      {
        baseName: 'docs',
        dir: fileURLToPath(new URL('../docs', import.meta.url)),
      },
    ],
    devProxy: {
      '/api': {
        target: `${process.env.NUXT_API_BASE || 'http://localhost:8080'}/api`,
        changeOrigin: false,
      },
    },
  },
  app: {
    head: {
      htmlAttrs: { lang: 'zh-CN' },
      // 站点标题模板在 app.vue 中根据「站点设置」动态生成，这里不再写死
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      ],
      // 首帧前应用用户上次选择的主题，避免浅色用户看到深色闪一下
      script: [
        {
          innerHTML:
            "(function(){try{if(localStorage.getItem('blog-theme')==='light'){document.documentElement.dataset.theme='light'}}catch(e){}})()",
          tagPosition: 'head',
        },
      ],
    },
  },
})
