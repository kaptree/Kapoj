<script setup lang="ts">
import { computed } from 'vue'

import FooterPill from '@/components/layout/FooterPill.vue'
import { useSiteStore } from '@/stores/site'

const GITHUB_URL = 'https://github.com/kaptree/Kapoj'

const site = useSiteStore()
const formattedVisits = computed(() => new Intl.NumberFormat('zh-CN').format(site.visitCount))
</script>

<template>
  <footer class="site-footer">
    <div class="site-footer__status" data-test="footer-status">
      <span class="site-footer__live">
        <span class="site-footer__pulse" aria-hidden="true" />
        运行中
      </span>

      <span class="site-footer__meter">
        <i class="pi pi-clock" aria-hidden="true" />
        <span
          >本站已运行 <strong>{{ site.runningDays }}</strong> 天</span
        >
      </span>

      <span v-if="site.footer.showVisits" class="site-footer__meter">
        <i class="pi pi-chart-line" aria-hidden="true" />
        <span
          >总访问量 <strong>{{ formattedVisits }}</strong></span
        >
      </span>
    </div>

    <nav class="site-footer__links" data-test="footer-links" aria-label="页脚导航">
      <FooterPill to="/thanks" icon="pi pi-heart" label="致谢名单" data-test="footer-link-thanks" />
      <FooterPill
        to="/about"
        icon="pi pi-info-circle"
        label="关于平台"
        data-test="footer-link-about"
      />
      <FooterPill
        icon="pi pi-tag"
        :label="site.version"
        tone="version"
        data-test="footer-version"
      />
      <FooterPill
        :href="GITHUB_URL"
        icon="pi pi-github"
        label="GitHub"
        tone="github"
        data-test="footer-github"
      />
    </nav>
  </footer>
</template>

<style scoped>
.site-footer {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  padding-top: var(--kapoj-space-4);
  margin-top: var(--kapoj-space-6);
  color: var(--kapoj-text-muted);
  font-size: 12px;
  line-height: 1.65;
  border-top: 1px solid var(--kapoj-border);
}

.site-footer::before {
  position: absolute;
  top: -1px;
  left: 0;
  width: min(240px, 35%);
  height: 1px;
  content: '';
  background: linear-gradient(90deg, var(--kapoj-brand), transparent);
  opacity: 0.65;
}

.site-footer__status {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 14px;
  align-items: center;
  padding: 9px 12px;
  background: linear-gradient(135deg, rgb(53 207 224 / 5%), transparent 58%), var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.site-footer__live {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  padding: 3px 9px;
  color: var(--kapoj-success);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.06em;
  background: color-mix(in srgb, var(--kapoj-success) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--kapoj-success) 24%, transparent);
  border-radius: 999px;
}

.site-footer__pulse {
  width: 6px;
  height: 6px;
  background: currentcolor;
  border-radius: 50%;
  box-shadow: 0 0 8px currentcolor;
  animation: site-footer-pulse 2.4s ease-in-out infinite;
}

.site-footer__meter {
  display: inline-flex;
  gap: 6px;
  align-items: baseline;
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.04em;
}

.site-footer__meter i {
  position: relative;
  top: 1px;
  color: var(--kapoj-primary);
  font-size: 11px;
}

.site-footer__meter strong {
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  font-weight: 600;
}

.site-footer__links {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2);
  align-items: center;
}

@keyframes site-footer-pulse {
  0%,
  100% {
    opacity: 1;
    transform: scale(1);
  }

  50% {
    opacity: 0.5;
    transform: scale(0.8);
  }
}

@media (max-width: 640px) {
  .site-footer {
    gap: var(--kapoj-space-2);
    padding-top: var(--kapoj-space-3);
    margin-top: var(--kapoj-space-5);
  }

  .site-footer__status {
    gap: 8px 12px;
    padding: 8px 10px;
  }

  .site-footer__links {
    gap: 6px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .site-footer__pulse {
    animation: none;
  }
}
</style>
