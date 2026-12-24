<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'

import CompanionDock from '@/components/companion/CompanionDock.vue'
import CompanionPageNote from '@/components/companion/CompanionPageNote.vue'
import AppNav from '@/components/layout/AppNav.vue'
import AppShell from '@/components/layout/AppShell.vue'
import SiteFooter from '@/components/layout/SiteFooter.vue'
import { useCompanionMute } from '@/composables/useCompanionMute'
import { useCompanionSync } from '@/composables/useCompanionSync'
import { useSiteStore } from '@/stores/site'

const route = useRoute()
const site = useSiteStore()
const { muted } = useCompanionMute()
const isAuthRoute = computed(() => route.name === 'login' || route.name === 'register')

useCompanionSync()

onMounted(() => {
  void site.recordVisit()
})
</script>

<template>
  <AppShell title-fallback="控制台" kicker="KAPOJ // CONSOLE" :show-user-menu="!isAuthRoute">
    <template #nav="{ navigate, collapsed }">
      <AppNav :collapsed="collapsed" @navigate="navigate" />
    </template>
    <p v-if="muted" class="companion-focus-chip">专注模式 · 伙伴已静默</p>
    <div class="default-page-flow">
      <CompanionPageNote />
      <RouterView />
    </div>
    <template #footer>
      <SiteFooter />
    </template>
  </AppShell>
  <CompanionDock />
</template>

<style scoped>
.default-page-flow {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  min-width: 0;
}

.companion-focus-chip {
  position: fixed;
  top: calc(var(--kapoj-header-height) + 8px);
  right: var(--kapoj-space-5);
  z-index: 29;
  display: inline-flex;
  align-items: center;
  padding: 2px 10px;
  margin: 0;
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.12em;
  color: var(--kapoj-text-secondary);
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border-strong);
  border-radius: 999px;
}

@media (max-width: 640px) {
  .companion-focus-chip {
    right: 16px;
  }
}
</style>
