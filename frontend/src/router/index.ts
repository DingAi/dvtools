import { createRouter, createWebHashHistory } from 'vue-router'
import MainPanel from '../layouts/MainPanel.vue'
import ToolPlaceholder from '../views/ToolPlaceholder.vue'
import { TOOLS } from '../config/tools'

const router = createRouter({
  // A desktop WebView has no SPA fallback on reload, so keep routes in the hash.
  history: createWebHashHistory(),
  routes: [
    {
      path: '/',
      component: MainPanel,
      redirect: `/${TOOLS[0].id}`,
      children: TOOLS.map((tool) => ({
        path: tool.id,
        name: tool.id,
        component: ToolPlaceholder,
        meta: { tool },
      })),
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
})

export default router
