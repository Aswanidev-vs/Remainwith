import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: () => import('../pages/HomePage.vue') },
    { path: '/login', name: 'login', component: () => import('../pages/LoginPage.vue') },
    { path: '/signup', name: 'signup', component: () => import('../pages/SignupPage.vue') },
    { path: '/dashboard', name: 'dashboard', component: () => import('../pages/DashboardPage.vue'), meta: { requiresAuth: true } },
    { path: '/journal', name: 'journal', component: () => import('../pages/JournalPage.vue'), meta: { requiresAuth: true } },
    { path: '/groups', name: 'groups', component: () => import('../pages/GroupsPage.vue'), meta: { requiresAuth: true } },
    { path: '/call', name: 'call', component: () => import('../pages/CallPage.vue'), meta: { requiresAuth: true } },
    { path: '/settings', name: 'settings', component: () => import('../pages/SettingsPage.vue'), meta: { requiresAuth: true } },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../pages/NotFoundPage.vue') },
  ],
})

export default router
