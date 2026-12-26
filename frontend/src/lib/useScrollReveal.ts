import { onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * Observes elements marked with [data-reveal] and adds `.is-visible` when they enter the viewport.
 * Respects `prefers-reduced-motion` by revealing all elements immediately.
 */
export function useScrollReveal() {
  const scrollProgress = ref(0)
  const scrollY = ref(0)
  let observer: IntersectionObserver | null = null
  let rafId = 0

  function updateScroll() {
    rafId = 0
    const y = window.scrollY || window.pageYOffset || 0
    scrollY.value = y
    const docHeight = document.documentElement.scrollHeight - window.innerHeight
    scrollProgress.value = docHeight > 0 ? Math.min(1, Math.max(0, y / docHeight)) : 0
  }

  function onScroll() {
    if (!rafId) {
      rafId = window.requestAnimationFrame(updateScroll)
    }
  }

  onMounted(() => {
    const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    const targets = Array.from(document.querySelectorAll<HTMLElement>('[data-reveal]'))

    if (prefersReduced || !('IntersectionObserver' in window)) {
      for (const el of targets) el.classList.add('is-visible')
      return
    }

    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-visible')
            observer?.unobserve(entry.target)
          }
        }
      },
      { threshold: 0.14, rootMargin: '0px 0px -40px 0px' },
    )

    for (const el of targets) {
      observer.observe(el)
    }

    updateScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
  })

  onBeforeUnmount(() => {
    observer?.disconnect()
    window.removeEventListener('scroll', onScroll)
    if (rafId) window.cancelAnimationFrame(rafId)
  })

  return { scrollProgress, scrollY }
}
