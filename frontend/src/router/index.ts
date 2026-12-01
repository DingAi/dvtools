import { createRouter, createWebHashHistory } from 'vue-router'
import MainPanel from '../layouts/MainPanel.vue'
import ToolPlaceholder from '../views/ToolPlaceholder.vue'
import { ALL_ITEMS, TOOL_GROUPS } from '../config/tools'

const router = createRouter({
  // A desktop WebView has no SPA fallback on reload, so keep routes in the hash.
  history: createWebHashHistory(),
  routes: [
    {
      path: '/',
      component: MainPanel,
      redirect: `/${ALL_ITEMS[0].path}`,
      children: [
        // Groups with several pages get a redirect to their first page.
        ...TOOL_GROUPS.filter((group) => group.items.length > 1).map((group) => ({
          path: group.id,
          redirect: `/${group.items[0].path}`,
        })),
        ...ALL_ITEMS.map((item) => ({
          path: item.path,
          name: item.id,
          component: ToolPlaceholder,
          meta: { item },
        })),
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
})

export default router
