import Vue from 'vue'
import Router from 'vue-router'

Vue.use(Router)

/* Layout */
import Layout from '@/layout'

// 移除多余的分号
// export const IP = process.env.VUE_APP_IP; // 这行现在可能导致 undefined
// 使用新的、更明确的变量名
export const BLOCKCHAIN_EXPLORER_IP = process.env.VUE_APP_BLOCKCHAIN_EXPLORER_IP
export const BLOCKCHAIN_EXPLORER_PORT = process.env.VUE_APP_BLOCKCHAIN_EXPLORER_PORT || '8080' // 提供一个默认端口以防万一

export const constantRoutes = [
  {
    path: '/login',
    component: () => import('@/views/login/index'),
    hidden: true
  },

  {
    path: '/404',
    component: () => import('@/views/404'),
    hidden: true
  },

  {
    path: '/',
    component: Layout,
    redirect: '/uplink',
    children: [{
      path: 'uplink',
      name: 'Uplink',
      component: () => import('@/views/uplink/index'),
      // 修复乱码：'溯源信息录入'
      meta: { title: '溯源信息录入', icon: 'el-icon-edit-outline' }
    }]
  },

  {
    path: '/trace',
    component: Layout,
    children: [{
      path: 'trace',
      name: 'Trace',
      component: () => import('@/views/trace/index'),
      // 修复乱码：'溯源查询'
      meta: { title: '溯源查询', icon: 'el-icon-search' }
    }]
  },

  {
    path: 'external-link',
    component: Layout,
    children: [
      {
        // 从环境变量中读取，并使用模板字符串
        // path: `http://${IP}:8080/`, // 旧的写法
        path: `http://${BLOCKCHAIN_EXPLORER_IP}:${BLOCKCHAIN_EXPLORER_PORT}/`, // 新的写法
        // 修复乱码：'区块链浏览器'
        meta: { title: '区块链浏览器', icon: 'el-icon-discover' }
      }
    ]
  },

  // 404 page must be placed at the end !!!
  { path: '*', redirect: '/404', hidden: true }
]

const createRouter = () => new Router({
  // mode: 'history', // require service support
  scrollBehavior: () => ({ y: 0 }),
  routes: constantRoutes
})

const router = createRouter()

// Detail see: https://github.com/vuejs/vue-router/issues/1234#issuecomment-357941465
export function resetRouter() {
  const newRouter = createRouter()
  router.matcher = newRouter.matcher // reset router
}

export default router
