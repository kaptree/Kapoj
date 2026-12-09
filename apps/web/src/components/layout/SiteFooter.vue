<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import AppBrand from '@/components/layout/AppBrand.vue'
import { useSiteStore } from '@/stores/site'

const site = useSiteStore()

const hasFiling = computed(() => Boolean(site.footer.icpNumber || site.footer.policeNumber))
const hasPoliceLink = computed(() => Boolean(site.footer.policeNumber && site.footer.policeUrl))
const formattedVisits = computed(() => new Intl.NumberFormat('zh-CN').format(site.visitCount))
</script>

<template>
  <footer class="site-footer">
    <div class="site-footer__glow" aria-hidden="true" />

    <div class="site-footer__grid">
      <section class="site-footer__brand" data-test="footer-brand">
        <AppBrand />
        <p v-if="site.home.tagline" class="site-footer__tagline">{{ site.home.tagline }}</p>
        <p v-if="site.footer.text" class="site-footer__text">{{ site.footer.text }}</p>

        <div class="site-footer__status" data-test="footer-status">
          <span class="site-footer__pulse" aria-hidden="true" />
          <span class="site-footer__status-label">运行中</span>
          <span class="site-footer__status-divider" aria-hidden="true">/</span>
          <span>本站已运行 {{ site.runningDays }} 天</span>
          <template v-if="site.footer.showVisits">
            <span class="site-footer__status-divider" aria-hidden="true">/</span>
            <span>总访问量 {{ formattedVisits }}</span>
          </template>
        </div>
      </section>

      <nav class="site-footer__col" aria-label="平台">
        <h2>平台</h2>
        <RouterLink data-test="footer-link-about" to="/about">关于平台</RouterLink>
        <RouterLink data-test="footer-link-thanks" to="/thanks">致谢名单</RouterLink>
        <RouterLink data-test="footer-link-help" to="/about#help">帮助文档</RouterLink>
      </nav>

      <nav class="site-footer__col" aria-label="学习">
        <h2>学习</h2>
        <RouterLink to="/problems">题库</RouterLink>
        <RouterLink to="/contests">比赛</RouterLink>
        <RouterLink to="/leaderboard">排行榜</RouterLink>
      </nav>

      <nav class="site-footer__col" aria-label="支持">
        <h2>支持</h2>
        <RouterLink data-test="footer-link-contact" to="/about#contact">联系我们</RouterLink>
        <RouterLink data-test="footer-link-privacy" to="/about#privacy">隐私政策</RouterLink>
        <RouterLink data-test="footer-link-terms" to="/about#terms">服务条款</RouterLink>
      </nav>
    </div>

    <div class="site-footer__bottom">
      <span v-if="site.footer.copyright" class="site-footer__copyright">
        {{ site.footer.copyright }}
      </span>

      <p v-if="hasFiling" class="site-footer__filing">
        <a
          v-if="site.footer.icpNumber"
          class="site-footer__icp"
          href="https://beian.miit.gov.cn/"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ site.footer.icpNumber }}
        </a>
        <span
          v-if="site.footer.icpNumber && site.footer.policeNumber"
          class="site-footer__divider"
          aria-hidden="true"
        >
          ·
        </span>
        <a
          v-if="hasPoliceLink"
          class="site-footer__police"
          :href="site.footer.policeUrl"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ site.footer.policeNumber }}
        </a>
        <span v-else-if="site.footer.policeNumber" class="site-footer__police-text">
          {{ site.footer.policeNumber }}
        </span>
      </p>

      <span
        class="site-footer__version"
        data-test="footer-version"
        :aria-label="`系统版本 ${site.version}`"
      >
        <span class="site-footer__version-dot" aria-hidden="true" />
        {{ site.version }}
      </span>
    </div>
  </footer>
</template>

<style scoped>
.site-footer {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  padding: var(--kapoj-space-5) 0 0;
  margin-top: var(--kapoj-space-6);
  overflow: hidden;
  color: var(--kapoj-text-muted);
  font-size: 12px;
  line-height: 1.65;
  border-top: 1px solid var(--kapoj-border);
}

.site-footer::before {
  position: absolute;
  inset: 0;
  pointer-events: none;
  content: '';
  background-image:
    linear-gradient(var(--kapoj-grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--kapoj-grid-line) 1px, transparent 1px);
  background-size: 32px 32px;
  mask-image: linear-gradient(to bottom, rgb(0 0 0 / 40%), transparent 75%);
}

.site-footer__glow {
  position: absolute;
  top: -120px;
  left: 8%;
  width: 420px;
  height: 220px;
  pointer-events: none;
  background: radial-gradient(ellipse at center, rgb(53 207 224 / 12%), transparent 70%);
  filter: blur(8px);
}

.site-footer__grid {
  position: relative;
  display: grid;
  grid-template-columns: minmax(240px, 1.6fr) repeat(3, minmax(110px, 0.7fr));
  gap: var(--kapoj-space-5);
}

.site-footer__brand {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  min-width: 0;
}

.site-footer__tagline {
  max-width: 34ch;
  margin: var(--kapoj-space-1) 0 0;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.site-footer__text {
  max-width: 42ch;
  margin: 0;
  white-space: pre-line;
  overflow-wrap: anywhere;
}

.site-footer__status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: var(--kapoj-space-1);
  color: var(--kapoj-text-muted);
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

.site-footer__status-divider {
  color: var(--kapoj-border-strong);
}

.site-footer__col {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
}

.site-footer__col h2 {
  margin: 0 0 var(--kapoj-space-1);
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.16em;
  text-transform: uppercase;
}

.site-footer__col a {
  width: fit-content;
  color: var(--kapoj-text-muted);
  text-decoration: none;
  transition:
    color var(--kapoj-transition),
    transform var(--kapoj-transition);
}

.site-footer__col a:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
  transform: translateX(2px);
}

.site-footer__col a:focus-visible {
  outline: 2px solid var(--kapoj-border-focus);
  outline-offset: 2px;
  border-radius: var(--kapoj-radius-xs);
}

.site-footer__bottom {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-3) 0;
  border-top: 1px solid var(--kapoj-border);
}

.site-footer__bottom p {
  margin: 0;
}

.site-footer__copyright {
  min-width: 0;
  color: var(--kapoj-text-muted);
  overflow-wrap: anywhere;
}

.site-footer__filing {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  min-width: 0;
  overflow-wrap: anywhere;
}

.site-footer__filing a {
  min-width: 0;
  color: var(--kapoj-text-muted);
  text-decoration: none;
  overflow-wrap: anywhere;
}

.site-footer__filing a:hover {
  color: var(--kapoj-primary);
  text-decoration: underline;
}

.site-footer__divider {
  color: var(--kapoj-text-muted);
}

.site-footer__version {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 8px;
  margin-left: auto;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-brand) 22%, transparent);
  border-radius: 999px;
}

.site-footer__version-dot {
  width: 4px;
  height: 4px;
  background: currentcolor;
  border-radius: 50%;
  box-shadow: 0 0 8px currentcolor;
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

@media (max-width: 960px) {
  .site-footer__grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .site-footer__brand {
    grid-column: 1 / -1;
  }
}

@media (max-width: 640px) {
  .site-footer {
    gap: var(--kapoj-space-3);
    padding-top: var(--kapoj-space-4);
    margin-top: var(--kapoj-space-5);
    font-size: 11px;
  }

  .site-footer__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--kapoj-space-4);
  }

  .site-footer__bottom {
    flex-direction: column;
    align-items: flex-start;
  }

  .site-footer__version {
    margin-left: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .site-footer__pulse {
    animation: none;
  }

  .site-footer__col a {
    transition: none;
  }

  .site-footer__col a:hover {
    transform: none;
  }
}
</style>
