import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { getToken } from '@/shared/utils/auth'
import { useUserStore } from '@/stores/user'
import { resolveView } from './view-map'

const staticRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/features/auth/LoginView.vue'),
    meta: { public: true },
  },
  {
    path: '/',
    name: 'layout',
    component: () => import('@/app/layout/AdminLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'dashboard',
        component: () => import('@/features/dashboard/DashboardView.vue'),
        meta: { title: '首页' },
      },
      {
        path: 'profile',
        name: 'profile',
        component: () => import('@/features/profile/ProfileView.vue'),
        meta: { title: '用户资料' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/features/auth/NotFoundView.vue'),
    meta: { public: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes: staticRoutes,
})

let dynamicReady = false

export function resetDynamicRoutes() {
  dynamicReady = false
}

function addMenuRoute(pageId: number, pagePath: string, pageName: string) {
  const loader = resolveView(pagePath)
  if (!loader) return false
  const name = `menu-${pageId}`
  if (router.hasRoute(name)) return false
  // 去掉前导 /，挂到 layout 下，最终路径仍为 /xxx
  const childPath = pagePath.replace(/^\//, '')
  if (!childPath) return false
  router.addRoute('layout', {
    path: childPath,
    name,
    component: loader,
    meta: { title: pageName, menuPath: pagePath },
  })
  return true
}

async function ensureDynamicRoutes() {
  const user = useUserStore()
  const firstPass = !dynamicReady
  if (!user.loaded) {
    await user.loadMenus()
  }
  let added = false
  for (const top of user.menus) {
    // 顶级菜单自身可路由（外部模块入口，如 /husky 智能工单）
    if (top.page_path && addMenuRoute(top.page_id, top.page_path, top.page_name)) {
      added = true
    }
    for (const child of top.child_page || []) {
      if (!child.page_path) continue
      if (addMenuRoute(child.page_id, child.page_path, child.page_name)) {
        added = true
      }
    }
  }
  dynamicReady = true
  // 首次或本轮新挂了路由时，重走匹配（避免落到 not-found）
  return firstPass || added
}

router.beforeEach(async (to) => {
  if (to.path === '/login') {
    if (getToken()) return { path: '/' }
    return true
  }

  if (!getToken()) {
    if (to.meta.public) return true
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  const user = useUserStore()
  try {
    const justAdded = await ensureDynamicRoutes()
    if (justAdded) {
      return { path: to.fullPath, replace: true }
    }
  } catch {
    user.logout()
    resetDynamicRoutes()
    return { path: '/login' }
  }

  if (to.name === 'layout' || to.path === '/') {
    const leaves = user.collectLeafPaths()
    if (leaves.length) return leaves[0]
  }

  return true
})

export default router
