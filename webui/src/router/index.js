import { createRouter, createWebHashHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import LoginView from '../views/LoginView.vue'
import ProfileView from '../views/ProfileView.vue'

const router = createRouter({
  history: createWebHashHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/login' },
    { path: '/login', component: LoginView },
    { path: '/home', component: HomeView, meta: { requiresAuth: true } },
    { path: '/profile', component: ProfileView, meta: { requiresAuth: true } },
  ]
})

router.beforeEach((to, from, next) => {
  const isAuthenticated = sessionStorage.getItem('authToken')

  if (to.path === '/login' && isAuthenticated) {
    next('/home')
  } else if (to.meta.requiresAuth && !isAuthenticated) {
    next('/login')
  } else if (to.path === '/profile' && !isAuthenticated) {
    next('/login')
  }else {
    next()
  }
})

export default router
