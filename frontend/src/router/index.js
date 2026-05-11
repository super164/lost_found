import { createRouter, createWebHashHistory } from 'vue-router'
import Home from '../views/Home.vue'
import Publish from '../views/Publish.vue'
import Detail from '../views/Detail.vue'
import User from '../views/User.vue'
import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import Admin from '../views/Admin.vue'
import Chat from '../views/Chat.vue'
import Inbox from '../views/Inbox.vue'

const routes = [
  { path: '/', name: 'Home', component: Home },
  { path: '/publish', name: 'Publish', component: Publish },
  { path: '/detail/:id', name: 'Detail', component: Detail },
  { path: '/user', name: 'User', component: User },
  { path: '/admin', name: 'Admin', component: Admin, meta: { requiresAdmin: true } },
  { path: '/inbox', name: 'Inbox', component: Inbox },
  { path: '/chat/:postId/:peerId', name: 'Chat', component: Chat },
  { path: '/login', name: 'Login', component: Login },
  { path: '/register', name: 'Register', component: Register }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token') || ''
  const loggedIn = !!token && localStorage.getItem('loggedIn') === 'true'
  const allowList = ['/login', '/register']
  if (!loggedIn && !allowList.includes(to.path)) return next({ path: '/login', query: { redirect: to.fullPath } })
  if (loggedIn && allowList.includes(to.path)) return next({ path: '/' })
  if (to.meta && to.meta.requiresAdmin) {
    const user = JSON.parse(localStorage.getItem('user') || '{}')
    if (user.role !== 'admin') return next({ path: '/' })
  }
  next()
})

export default router
