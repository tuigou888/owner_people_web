export default defineNuxtConfig({
  compatibilityDate: '2026-01-01',
  devtools: { enabled: false },
  css: ['~/assets/css/main.css', '~/assets/css/docs.css'],
  runtimeConfig: {
    // 服务端渲染时的 API 地址（容器内走服务名，如 http://api:8080）
    apiBase: process.env.NUXT_API_BASE || 'http://localhost:8080',
    public: {
      // 浏览器端的 API 地址（默认本机 8080）
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080',
    },
  },
  app: {
    head: {
      htmlAttrs: { lang: 'zh-CN' },
      titleTemplate: '%s · 贾晓宸的技术博客',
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
