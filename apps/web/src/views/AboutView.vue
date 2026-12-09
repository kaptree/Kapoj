<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { ApiError } from '@/api/http'
import { getSiteAbout } from '@/api/site'
import type { SiteAboutContent } from '@/api/types'
import MarkdownView from '@/components/MarkdownView.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import { useTheme } from '@/theme/theme'

const SECTIONS = [
  { key: 'about', label: '关于平台' },
  { key: 'contact', label: '联系我们' },
  { key: 'privacy', label: '隐私政策' },
  { key: 'terms', label: '服务条款' },
  { key: 'help', label: '帮助文档' },
] as const

const EMPTY_ABOUT: SiteAboutContent = {
  about: '',
  contact: '',
  privacy: '',
  terms: '',
  help: '',
}

const { isDark } = useTheme()
const data = ref<SiteAboutContent | null>(null)
const content = computed<SiteAboutContent>(() => data.value ?? EMPTY_ABOUT)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await getSiteAbout()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '加载关于平台失败，请稍后再试'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="about-page">
    <header class="about-hero">
      <p class="about-hero__eyebrow">ABOUT // PLATFORM</p>
      <h1 class="about-hero__title" data-test="about-title">关于平台</h1>
      <p class="about-hero__lead">
        了解 kapOJ 的定位、联系方式、隐私政策、服务条款与帮助文档。
      </p>
    </header>

    <AppLoadingState v-if="loading && !data" label="正在加载关于平台" />
    <AppErrorState v-else-if="error && !data" :description="error" @retry="load" />

    <div v-else-if="data" class="about-layout">
      <nav class="about-nav" data-test="about-nav" aria-label="关于平台目录">
        <a v-for="section in SECTIONS" :key="section.key" :href="`#${section.key}`">
          {{ section.label }}
        </a>
      </nav>

      <div class="about-content">
        <section
          v-for="section in SECTIONS"
          :id="section.key"
          :key="section.key"
          class="about-section"
          :data-test="`about-section-${section.key}`"
        >
          <h2>{{ section.label }}</h2>
          <MarkdownView
            v-if="content[section.key]"
            :source="content[section.key]"
            :theme="isDark ? 'dark' : 'light'"
          />
          <p v-else class="about-section__empty" :data-test="`about-empty-${section.key}`">
            该部分内容暂未完善。
          </p>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.about-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-5);
  max-width: var(--kapoj-content-max);
  margin: 0 auto;
}

.about-hero {
  position: relative;
  padding: var(--kapoj-space-6) var(--kapoj-space-5);
  overflow: hidden;
  background:
    radial-gradient(circle at 10% 20%, rgb(53 207 224 / 12%), transparent 36%),
    linear-gradient(135deg, rgb(167 139 250 / 7%), transparent 55%),
    var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.about-hero::after {
  position: absolute;
  inset: 0;
  pointer-events: none;
  content: '';
  background-image:
    linear-gradient(var(--kapoj-grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--kapoj-grid-line) 1px, transparent 1px);
  background-size: 36px 36px;
  mask-image: linear-gradient(to bottom, rgb(0 0 0 / 40%), transparent 85%);
}

.about-hero__eyebrow {
  position: relative;
  z-index: 1;
  margin: 0 0 var(--kapoj-space-2);
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.2em;
}

.about-hero__title {
  position: relative;
  z-index: 1;
  margin: 0;
  color: var(--kapoj-text);
  font-size: clamp(1.7rem, 4vw, 2.5rem);
  letter-spacing: -0.04em;
}

.about-hero__lead {
  position: relative;
  z-index: 1;
  max-width: 62ch;
  margin: var(--kapoj-space-3) 0 0;
  color: var(--kapoj-text-secondary);
  font-size: 14px;
  line-height: 1.8;
}

.about-layout {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr);
  gap: var(--kapoj-space-5);
  align-items: start;
}

.about-nav {
  position: sticky;
  top: calc(var(--kapoj-header-height) + var(--kapoj-space-4));
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--kapoj-space-3);
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.about-nav a {
  padding: 7px 10px;
  color: var(--kapoj-text-muted);
  font-size: 12px;
  text-decoration: none;
  border-radius: var(--kapoj-radius-sm);
  transition:
    color var(--kapoj-transition),
    background var(--kapoj-transition);
}

.about-nav a:hover,
.about-nav a:focus-visible {
  color: var(--kapoj-primary);
  background: var(--kapoj-primary-soft);
  text-decoration: none;
  outline: none;
}

.about-content {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  min-width: 0;
}

.about-section {
  padding: var(--kapoj-space-5);
  scroll-margin-top: calc(var(--kapoj-header-height) + var(--kapoj-space-4));
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.about-section h2 {
  margin: 0 0 var(--kapoj-space-3);
  color: var(--kapoj-text);
  font-size: 1.05rem;
  letter-spacing: -0.01em;
}

.about-section__empty {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.about-section :deep(.markdown-view) {
  color: var(--kapoj-text-secondary);
  font-size: 13px;
  line-height: 1.8;
}

.about-section :deep(.markdown-view a) {
  color: var(--kapoj-primary);
}

@media (max-width: 960px) {
  .about-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .about-nav {
    position: static;
    flex-direction: row;
    gap: var(--kapoj-space-1);
    overflow-x: auto;
    scrollbar-width: thin;
  }

  .about-nav a {
    flex: none;
    white-space: nowrap;
  }
}

@media (max-width: 640px) {
  .about-hero,
  .about-section {
    padding: var(--kapoj-space-4);
  }
}
</style>
