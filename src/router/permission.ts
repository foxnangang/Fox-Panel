import type { Router } from 'vue-router'
import { useAuthStore } from '@/store'

export function setupPageGuard(router: Router) {
  router.beforeEach(async (to, from, next) => {
    const authStore = useAuthStore()
    // 非管理员路由拦截（统一从 authStore 读取当前登录态角色）
    if (authStore.userInfo?.role !== 1 && to.path.includes('admin'))
      next({ name: '404' })
    else
      next()
  })

  router.afterEach(() => {
    document.title = 'Fox-Panel'
  })
}
