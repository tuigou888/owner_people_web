/**
 * v-reveal：元素进入视口时添加 reveal-in，触发淡入上移。
 * 必须在服务端也注册（提供 getSSRProps），否则 SSR 渲染指令会报错；
 * 真正的观察逻辑只在客户端 mounted 阶段执行。
 */
export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.vueApp.directive('reveal', {
    getSSRProps() {
      return {}
    },
    mounted(el: HTMLElement) {
      el.classList.add('reveal')
      if (!('IntersectionObserver' in window)) {
        el.classList.add('reveal-in')
        return
      }
      const io = new IntersectionObserver(
        (entries) => {
          for (const entry of entries) {
            if (entry.isIntersecting) {
              el.classList.add('reveal-in')
              io.unobserve(el)
            }
          }
        },
        { threshold: 0.12, rootMargin: '0px 0px -40px 0px' },
      )
      io.observe(el)
    },
    unmounted(el: HTMLElement) {
      el.classList.remove('reveal', 'reveal-in')
    },
  })
})
