import Vue from 'vue'
import VueRouter from 'vue-router'

Vue.use(VueRouter)

const router = new VueRouter({
  mode: 'history',
  base: process.env.BASE_URL,
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import("@/views/home/Home.vue"),
      meta: {
        showHeader: true,
      }
    },
    {
      path: '/404',
      name: 'error-404',
      component: () => import('@/views/error/Error404.vue'),
      meta: {
        showHeader: true,
      }
    }
  ]
})

router.beforeEach(async(to, from, next) =>
  next(
    to.matched.length > 0 ? true : { name: 'error-404' }
  )
)

export default router
