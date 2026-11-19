import { createRouter, createWebHistory } from 'vue-router'
import { ensureMe, allowed } from '@/api/access'
import { session } from '@/api/session'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: () => import('@/views/AuthView.vue'), meta: { public: true } },
    { path: '/register', component: () => import('@/views/AuthView.vue'), props: { register: true }, meta: { public: true } },
    {
      path: '/',
      component: () => import('@/layouts/AppLayout.vue'),
      children: [
        { path: '', component: () => import('@/views/AuctionsView.vue') },
        { path: 'auctions/new', component: () => import('@/views/AuctionFormView.vue'), meta: { permission: 'auction.create' } },
        { path: 'auctions/:id/edit', component: () => import('@/views/AuctionFormView.vue'), meta: { permission: 'auction.update' } },
        { path: 'auctions/:id', component: () => import('@/views/AuctionDetailView.vue') },
        { path: 'campaigns', component: () => import('@/views/CampaignsView.vue') },
        { path: 'campaigns/new', component: () => import('@/views/CampaignFormView.vue') },
        { path: 'campaigns/:id/edit', component: () => import('@/views/CampaignDetailView.vue') },
        { path: 'campaigns/:id', component: () => import('@/views/CampaignDetailView.vue') },
        { path: 'campaigns/:campaignId/creatives/new', component: () => import('@/views/CreativeFormView.vue') },
        { path: 'campaigns/:campaignId/creatives/:id/edit', component: () => import('@/views/CreativeFormView.vue') },
        { path: 'campaigns/:campaignId/creatives/:id', component: () => import('@/views/CreativeDetailView.vue') },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.public) {
    if (session() && (to.path === '/login' || to.path === '/register')) return '/'
    return true
  }
  if (!session()) return { path: '/login', query: { next: to.fullPath } }
  await ensureMe()
  const permission = to.meta.permission
  if (typeof permission === 'string' && !allowed(permission)) return '/'
  return true
})

export default router
