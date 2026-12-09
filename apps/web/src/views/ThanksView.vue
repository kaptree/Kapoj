<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { ApiError } from '@/api/http'
import { getSiteThanks } from '@/api/site'
import type { SiteThanksView } from '@/api/types'
import ThanksCodeRain from '@/components/thanks/ThanksCodeRain.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import { useSiteStore } from '@/stores/site'

const site = useSiteStore()
const data = ref<SiteThanksView | null>(null)
const loading = ref(true)
const error = ref('')

const qrSrc = computed(() => (data.value?.qrUrl ? site.assetUrl(data.value.qrUrl) : ''))

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await getSiteThanks()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '加载感谢页失败，请稍后再试'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="thanks-page">
    <header class="thanks-hero">
      <p class="thanks-hero__eyebrow">THANKS // 致谢名单</p>
      <h1 class="thanks-hero__title" data-test="thanks-title">感谢每一位同行者</h1>
      <p v-if="data?.message" class="thanks-hero__message" data-test="thanks-message">
        {{ data.message }}
      </p>
    </header>

    <AppLoadingState v-if="loading && !data" label="正在加载致谢名单" />
    <AppErrorState v-else-if="error && !data" :description="error" @retry="load" />

    <div v-else-if="data" class="thanks-layout">
      <section class="thanks-terminal" aria-labelledby="thanks-terminal-title">
        <header class="thanks-terminal__head">
          <h2 id="thanks-terminal-title">致谢终端</h2>
          <span class="thanks-terminal__live">
            <span class="thanks-terminal__dot" aria-hidden="true" />
            LIVE
          </span>
        </header>

        <ThanksCodeRain v-if="data.donors.length" :names="data.donors" />
        <div v-else class="thanks-terminal__empty">
          <i class="pi pi-terminal" aria-hidden="true" />
          <p>名单正在整理中</p>
          <span>感谢每一份关注与支持</span>
        </div>
      </section>

      <aside class="thanks-support" aria-labelledby="thanks-support-title">
        <p class="thanks-support__kicker">SUPPORT</p>
        <h2 id="thanks-support-title">捐赠支持</h2>
        <p class="thanks-support__copy">
          如果你愿意，可以扫码支持平台继续运行。每一份帮助都会用在题库、评测与日常维护上。
        </p>

        <div v-if="qrSrc" class="thanks-qr" data-test="thanks-qr">
          <img data-test="thanks-qr-image" :src="qrSrc" alt="捐赠二维码" />
        </div>
        <div v-else class="thanks-qr thanks-qr--empty" data-test="thanks-qr-placeholder">
          <i class="pi pi-qrcode" aria-hidden="true" />
          <span>捐赠通道准备中</span>
        </div>

        <p class="thanks-support__count" data-test="thanks-donor-count">
          共 {{ data.donors.length }} 位捐赠者
        </p>
        <p class="thanks-support__note">感谢你的关注</p>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.thanks-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-5);
  max-width: var(--kapoj-content-max);
  margin: 0 auto;
}

.thanks-hero {
  position: relative;
  padding: var(--kapoj-space-6) var(--kapoj-space-5);
  overflow: hidden;
  background:
    radial-gradient(circle at 12% 20%, rgb(53 207 224 / 14%), transparent 38%),
    linear-gradient(135deg, rgb(167 139 250 / 8%), transparent 52%),
    var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.thanks-hero::after {
  position: absolute;
  inset: 0;
  pointer-events: none;
  content: '';
  background-image:
    linear-gradient(var(--kapoj-grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--kapoj-grid-line) 1px, transparent 1px);
  background-size: 36px 36px;
  mask-image: linear-gradient(to bottom, rgb(0 0 0 / 45%), transparent 85%);
}

.thanks-hero__eyebrow {
  position: relative;
  z-index: 1;
  margin: 0 0 var(--kapoj-space-2);
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.2em;
}

.thanks-hero__title {
  position: relative;
  z-index: 1;
  margin: 0;
  color: var(--kapoj-text);
  font-size: clamp(1.8rem, 4vw, 2.8rem);
  letter-spacing: -0.04em;
}

.thanks-hero__message {
  position: relative;
  z-index: 1;
  max-width: 62ch;
  margin: var(--kapoj-space-3) 0 0;
  color: var(--kapoj-text-secondary);
  font-size: 14px;
  line-height: 1.8;
}

.thanks-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.75fr) minmax(260px, 0.85fr);
  gap: var(--kapoj-space-4);
  align-items: stretch;
}

.thanks-terminal,
.thanks-support {
  min-width: 0;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.thanks-terminal {
  display: flex;
  flex-direction: column;
  padding: var(--kapoj-space-3);
}

.thanks-terminal__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  padding: 0 var(--kapoj-space-1) var(--kapoj-space-3);
}

.thanks-terminal__head h2 {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 0.95rem;
}

.thanks-terminal__live {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  color: var(--kapoj-success);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.12em;
}

.thanks-terminal__dot {
  width: 6px;
  height: 6px;
  background: currentcolor;
  border-radius: 50%;
  box-shadow: 0 0 10px currentcolor;
  animation: thanks-live 2s ease-in-out infinite;
}

.thanks-terminal__empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  align-items: center;
  justify-content: center;
  min-height: 360px;
  color: var(--kapoj-text-muted);
  text-align: center;
}

.thanks-terminal__empty i {
  font-size: 1.8rem;
  color: var(--kapoj-primary);
}

.thanks-terminal__empty p {
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  letter-spacing: 0.08em;
}

.thanks-terminal__empty span {
  font-size: 11px;
}

.thanks-support {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  align-items: flex-start;
  padding: var(--kapoj-space-5);
}

.thanks-support__kicker {
  margin: 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.18em;
}

.thanks-support h2 {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 1.1rem;
}

.thanks-support__copy {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
  line-height: 1.7;
}

.thanks-qr {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  aspect-ratio: 1;
  padding: var(--kapoj-space-3);
  margin: var(--kapoj-space-2) 0;
  background:
    linear-gradient(135deg, rgb(53 207 224 / 8%), transparent 60%),
    var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border-strong);
  border-radius: var(--kapoj-radius-md);
}

.thanks-qr img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: #fff;
  border-radius: var(--kapoj-radius-xs);
}

.thanks-qr--empty {
  flex-direction: column;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-muted);
  font-size: 11px;
  border-style: dashed;
}

.thanks-qr--empty i {
  font-size: 2rem;
  color: var(--kapoj-primary);
}

.thanks-support__count {
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
}

.thanks-support__note {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

@keyframes thanks-live {
  0%,
  100% {
    opacity: 1;
  }

  50% {
    opacity: 0.35;
  }
}

@media (max-width: 960px) {
  .thanks-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .thanks-qr {
    max-width: 320px;
  }
}

@media (max-width: 640px) {
  .thanks-hero {
    padding: var(--kapoj-space-5) var(--kapoj-space-4);
  }

  .thanks-terminal__empty {
    min-height: 280px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .thanks-terminal__dot {
    animation: none;
  }
}
</style>
