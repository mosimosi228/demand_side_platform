import { createRouter, createWebHistory } from 'vue-router'
import { ensureMe, allowed, allowedAny, currentMe } from '@/api/access'
import { session } from '@/api/session'

const SOURCE_PERMISSIONS = ['source.create', 'source.update', 'source.delete']

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: () => import('@/views/AuthView.vue'), meta: { public: true } },
    { path: '/login/google', component: () => import('@/views/GoogleReturnView.vue'), meta: { public: true } },
    { path: '/register', component: () => import('@/views/AuthView.vue'), props: { register: true }, meta: { public: true } },
    { path: '/email/confirm', component: () => import('@/views/EmailConfirmView.vue'), meta: { public: true } },
    {
      path: '/',
      component: () => import('@/layouts/AppLayout.vue'),
      children: [
        { path: '', component: () => import('@/views/AuctionsView.vue') },
        { path: 'auctions/new', component: () => import('@/views/AuctionFormView.vue'), meta: { permission: 'auction.create' } },
        {
          path: 'auctions/:id/edit',
          component: () => import('@/views/AuctionDetailView.vue'),
          meta: { permission: 'auction.update' },
          beforeEnter: (to) => `/auctions/${String(to.params.id)}`,
        },
        { path: 'auctions/:id', component: () => import('@/views/AuctionDetailView.vue') },
        { path: 'campaigns', component: () => import('@/views/CampaignsView.vue') },
        {
          path: 'campaigns/new',
          component: () => import('@/views/CampaignFormView.vue'),
          beforeEnter: () => (currentMe().value?.email_verified === true ? true : '/campaigns'),
        },
        { path: 'campaigns/:id/edit', component: () => import('@/views/CampaignDetailView.vue') },
        { path: 'campaigns/:id', component: () => import('@/views/CampaignDetailView.vue') },
        { path: 'auction-test', component: () => import('@/views/AuctionTestView.vue'), meta: { permission: 'auction.test' } },
        { path: 'campaigns/:campaignId/creatives/new', component: () => import('@/views/CreativeFormView.vue') },
        { path: 'campaigns/:campaignId/creatives/:id/edit', component: () => import('@/views/CreativeFormView.vue') },
        { path: 'campaigns/:campaignId/creatives/:id', component: () => import('@/views/CreativeDetailView.vue') },
        { path: 'sources', component: () => import('@/views/SourcesView.vue'), meta: { permissionsAny: SOURCE_PERMISSIONS } },
        { path: 'targets', component: () => import('@/views/TargetsView.vue'), meta: { permission: 'target_dictionary.access' } },
        { path: 'stats', component: () => import('@/views/StatsView.vue') },
        { path: 'balance', component: () => import('@/views/BalanceView.vue') },
        { path: 'finance', component: () => import('@/views/FinanceView.vue'), meta: { permission: 'finance.full_access' } },
        { path: 'profile', component: () => import('@/views/ProfileView.vue') },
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
  const permissionsAny = to.meta.permissionsAny
  if (Array.isArray(permissionsAny) && !allowedAny(...permissionsAny.map(String))) return '/'
  return true
})

export default router
