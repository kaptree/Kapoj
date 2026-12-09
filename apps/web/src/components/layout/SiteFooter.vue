<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import { useSiteStore } from '@/stores/site'

const GITHUB_URL = 'https://github.com/kaptree/Kapoj'

const site = useSiteStore()
const formattedVisits = computed(() => new Intl.NumberFormat('zh-CN').format(site.visitCount))
</script>

<template>
  <footer class="site-footer">
    <div class="site-footer__status" data-test="footer-status">
      <span class="site-footer__pulse" aria-hidden="true" />
      <span class="site-footer__status-label">运行中</span>
      <span class="site-footer__divider" aria-hidden="true">/</span>
      <span>本站已运行 {{ site.runningDays }} 天</span>
      <template v-if="site.footer.showVisits">
        <span class="site-footer__divider" aria-hidden="true">/</span>
        <span>总访问量 {{ formattedVisits }}</span>
      </template>
    </div>

    <div class="site-footer__links" data-test="footer-links">
      <RouterLink data-test="footer-link-thanks" to="/thanks">致谢名单</RouterLink>
      <RouterLink data-test="footer-link-about" to="/about">关于平台</RouterLink>
      <span
        class="site-footer__version"
        data-test="footer-version"
        :aria-label="`系统版本 ${site.version}`"
      >
        {{ site.version }}
      </span>
      <a
        class="site-footer__github"
        data-test="footer-github"
        :href="GITHUB_URL"
        target="_blank"
        rel="noopener noreferrer"
      >
        <svg
          class="site-footer__github-icon"
          viewBox="0 0 16 16"
          width="14"
          height="14"
          aria-hidden="true"
          focusable="false"
        >
          <path
            fill="currentColor"
            d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0 0 16 8c0-4.42-3.58-8-8-8z"
          />
        </svg>
        GitHub
      </a>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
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

.site-footer__status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.04em;
}

.site-footer__pulse {
  width: 7px;
  height: 7px;
  background: var(--kapoj-success);
  border-radius: 50%;
  box-shadow: 0 0 0 3px rgb(52 211 153 / 14%);
  animation: site-footer-pulse 2.4s ease-in-out infinite;
}

.site-footer__status-label {
  color: var(--kapoj-success);
}

.site-footer__divider {
  color: var(--kapoj-border-strong);
}

.site-footer__links {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-3);
  padding-top: var(--kapoj-space-3);
  border-top: 1px solid var(--kapoj-border);
}

.site-footer__links a {
  color: var(--kapoj-text-muted);
  text-decoration: none;
  transition: color var(--kapoj-transition);
}

.site-footer__links a:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
}

.site-footer__links a:focus-visible {
  outline: 2px solid var(--kapoj-border-focus);
  outline-offset: 2px;
  border-radius: var(--kapoj-radius-xs);
}

.site-footer__version {
  padding: 2px 8px;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-brand) 22%, transparent);
  border-radius: 999px;
}

.site-footer__github {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  margin-left: auto;
}

.site-footer__github-icon {
  flex: none;
}

@keyframes site-footer-pulse {
  0%,
  100% {
    opacity: 1;
    transform: scale(1);
  }

  50% {
    opacity: 0.55;
    transform: scale(0.82);
  }
}

@media (max-width: 640px) {
  .site-footer {
    gap: var(--kapoj-space-2);
    padding-top: var(--kapoj-space-3);
    margin-top: var(--kapoj-space-5);
    font-size: 11px;
  }

  .site-footer__github {
    margin-left: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .site-footer__pulse {
    animation: none;
  }
}
</style>
