import Vue from 'vue'
import store from "@/store";
import VueRouter from 'vue-router'
import authRoutes from '@/router/routes/auth'
import raceRoutes from '@/router/routes/race'
import classRoutes from '@/router/routes/class'
import AuthService from "@/services/auth.service";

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
        requiresAuth: true,
      }
    },
    ...authRoutes,
    ...classRoutes,
    ...raceRoutes,
    {
      path: '/404',
      name: 'error-404',
      component: () => import('@/views/error/Error404.vue'),
      meta: {
        showHeader: true,
        requiresAuth: true,
      }
    }
  ]
})

router.beforeEach(async(to, from, next) => {
  try {
    if (AuthService.isAuthenticated()) {
      await store.dispatch('auth/fetchUser');
    }
  } catch (error) {
    throw error;
  }

  if (to.matched.length === 0) {
    return next(AuthService.isAuthenticated() ? '/404' : '/login');
  }

  if (to.matched.some(record => record.meta.requiresAdmin)) {
    if (!AuthService.isAuthenticated() || !AuthService.isAdmin()) {
      return next('/404');
    }
  }

  if (to.matched.some(record => record.meta.requiresAuth)) {
    if (!AuthService.isAuthenticated()) {
      return next('/login');
    }
  }

  if (to.matched.some(record => record.meta.guestOnly)) {
    if (AuthService.isAuthenticated()) {
      return next('/');
    }
  }

  next();
});

export default router
