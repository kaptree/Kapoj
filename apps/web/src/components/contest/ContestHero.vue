<script setup lang="ts">
import Button from 'primevue/button'
import type { RouteLocationRaw } from 'vue-router'

import type { ContestDetail } from '@/api/types'
import ContestCountdown from '@/components/contest/ContestCountdown.vue'
import ContestStatusTag from '@/components/contest/ContestStatusTag.vue'
import { contestModeLabel, registerTypeLabel } from '@/utils/contest'
import { formatDateTime } from '@/utils/format'

const timeZoneLabel = (() => {
  const offset = -new Date().getTimezoneOffset()
  const sign = offset >= 0 ? '+' : '-'
  const abs = Math.abs(offset)
  const hours = Math.floor(abs / 60)
  const minutes = abs % 60
  return `UTC${sign}${hours}${minutes > 0 ? `:${String(minutes).padStart(2, '0')}` : ''}`
})()

type CountdownPhase = 'upcoming' | 'running' | 'ended'

const props = defineProps<{
  contest: ContestDetail
  serverSkewMs: number
  canRegister: boolean
  isLoggedIn: boolean
  canReadParticipants: boolean
  canEdit: boolean
  canClone: boolean
  canDelete: boolean
  loginTo: RouteLocationRaw
}>()

const emit = defineEmits<{
  register: []
  participants: []
  edit: []
  clone: []
  remove: []
  phaseChange: [phase: CountdownPhase]
}>()
</script>

<template>
  <header class="contest-hero" :class="`contest-hero--${props.contest.status}`">
    <div class="contest-hero__grid" aria-hidden="true" />
    <div class="contest-hero__main">
      <nav class="contest-hero__breadcrumb" aria-label="面包屑">
        <RouterLink :to="{ name: 'contests' }" class="contest-hero__breadcrumb-link">
          <i class="pi pi-trophy" aria-hidden="true" />
          比赛
        </RouterLink>
        <i class="pi pi-angle-right" aria-hidden="true" />
        <span>比赛详情</span>
      </nav>

      <p class="contest-hero__eyebrow">CONTEST // ARENA</p>

      <div class="contest-hero__tags">
        <ContestStatusTag :status="props.contest.status" />
        <span class="contest-hero__chip">{{ registerTypeLabel(props.contest.registerType) }}</span>
        <span class="contest-hero__chip">
          {{ props.contest.isPublic ? '公开比赛' : '非公开比赛' }}
        </span>
        <span v-if="props.contest.isRated" class="contest-hero__chip contest-hero__chip--rated">
          <i class="pi pi-star-fill" aria-hidden="true" />
          Rated
        </span>
        <span
          v-if="props.contest.registered"
          class="contest-hero__chip contest-hero__chip--registered"
        >
          <i class="pi pi-check" aria-hidden="true" />
          已报名
        </span>
      </div>

      <h1 class="contest-hero__title">{{ props.contest.title }}</h1>
      <p class="contest-hero__subtitle">查看赛程、题目、榜单与比赛公告。</p>

      <ContestCountdown
        class="contest-hero__countdown"
        :start-time="props.contest.startTime"
        :end-time="props.contest.endTime"
        :server-skew-ms="props.serverSkewMs"
        @phase-change="emit('phaseChange', $event)"
      />
    </div>

    <div class="contest-hero__side">
      <dl class="contest-hero__facts">
        <div class="contest-fact">
          <dt>
            <i class="pi pi-calendar" aria-hidden="true" />
            开始时间
          </dt>
          <dd class="num">
            {{ formatDateTime(props.contest.startTime) }}
            <span class="contest-fact__tz">{{ timeZoneLabel }}</span>
          </dd>
        </div>
        <div class="contest-fact">
          <dt>
            <i class="pi pi-calendar-times" aria-hidden="true" />
            结束时间
          </dt>
          <dd class="num">
            {{ formatDateTime(props.contest.endTime) }}
            <span class="contest-fact__tz">{{ timeZoneLabel }}</span>
          </dd>
        </div>
        <div class="contest-fact contest-fact--inline">
          <dt>
            <i class="pi pi-users" aria-hidden="true" />
            参赛人数
          </dt>
          <dd>
            <span class="num">{{ props.contest.participantCount }}</span> 人报名
          </dd>
        </div>
        <div class="contest-fact contest-fact--inline">
          <dt>
            <i class="pi pi-flag" aria-hidden="true" />
            赛制
          </dt>
          <dd>{{ contestModeLabel(props.contest.mode) }}</dd>
        </div>
      </dl>

      <div class="contest-hero__actions">
        <Button
          v-if="props.canRegister"
          label="报名"
          icon="pi pi-user-plus"
          class="contest-hero__primary"
          @click="emit('register')"
        />
        <RouterLink v-else-if="!props.isLoggedIn" :to="props.loginTo" class="login-link">
          <Button label="登录后报名" icon="pi pi-sign-in" class="contest-hero__primary" />
        </RouterLink>
        <Button
          v-if="props.canReadParticipants"
          label="报名用户"
          icon="pi pi-users"
          severity="secondary"
          outlined
          @click="emit('participants')"
        />
        <Button
          v-if="props.canEdit"
          label="编辑"
          icon="pi pi-pencil"
          severity="secondary"
          text
          @click="emit('edit')"
        />
        <Button
          v-if="props.canClone"
          label="克隆"
          icon="pi pi-copy"
          severity="secondary"
          text
          @click="emit('clone')"
        />
        <Button
          v-if="props.canDelete"
          label="删除"
          icon="pi pi-trash"
          severity="danger"
          outlined
          @click="emit('remove')"
        />
      </div>
    </div>
  </header>
</template>

<style scoped>
.contest-hero {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.3fr) minmax(280px, 0.85fr);
  align-items: center;
  gap: 24px;
  padding: 24px 26px;
  overflow: hidden;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-xl);
  box-shadow: var(--kapoj-shadow-xs);
}

.contest-hero--running {
  border-color: color-mix(in srgb, var(--kapoj-success) 24%, var(--kapoj-border));
}

.contest-hero--upcoming {
  border-color: color-mix(in srgb, var(--kapoj-info) 24%, var(--kapoj-border));
}

.contest-hero__grid {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(var(--kapoj-grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--kapoj-grid-line) 1px, transparent 1px);
  background-size: 32px 32px;
  mask-image: linear-gradient(115deg, transparent 0%, rgb(0 0 0 / 65%) 55%, transparent 100%);
}

.contest-fact__tz {
  margin-left: 6px;
  color: var(--kapoj-text-muted);
  font-size: 11px;
  font-weight: 500;
}

.contest-hero__main,
.contest-hero__side {
  position: relative;
  min-width: 0;
}

.contest-hero__main {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.contest-hero__breadcrumb {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.contest-hero__breadcrumb .pi {
  font-size: 10px;
}

.contest-hero__breadcrumb-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--kapoj-text-secondary);
  text-decoration: none;
}

.contest-hero__breadcrumb-link:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
}

.contest-hero__eyebrow {
  margin: 2px 0 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.contest-hero__tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.contest-hero__chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  font-weight: 600;
  line-height: 1.5;
  white-space: nowrap;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: 6px;
}

.contest-hero__chip--rated {
  color: var(--kapoj-warning);
  background: color-mix(in srgb, var(--kapoj-warning) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-warning) 26%, transparent);
}

.contest-hero__chip--registered {
  color: var(--kapoj-success);
  background: color-mix(in srgb, var(--kapoj-success) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-success) 26%, transparent);
}

.contest-hero__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: clamp(1.5rem, 1.2rem + 1vw, 2rem);
  font-weight: 700;
  line-height: 1.25;
  letter-spacing: -0.02em;
  overflow-wrap: anywhere;
}

.contest-hero__subtitle {
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-size: 13px;
}

.contest-hero__countdown {
  align-self: flex-start;
  margin-top: 2px;
}

.contest-hero__side {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 16px;
}

.contest-hero__facts {
  display: grid;
  gap: 10px;
  margin: 0;
}

.contest-fact {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 10px 12px;
  background: color-mix(in srgb, var(--kapoj-surface-raised) 82%, transparent);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.contest-fact--inline {
  flex-direction: row;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 12px;
}

.contest-fact dt {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--kapoj-text-muted);
  font-size: 11px;
  font-weight: 600;
}

.contest-fact dt .pi {
  font-size: 11px;
}

.contest-fact dd {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 12px;
  line-height: 1.5;
}

.contest-hero__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.login-link {
  display: inline-flex;
  text-decoration: none;
}

.login-link:hover {
  text-decoration: none;
}

@media (max-width: 960px) {
  .contest-hero {
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
  }

  .contest-hero__facts {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .contest-hero {
    padding: 18px 16px;
  }

  .contest-hero__facts {
    grid-template-columns: minmax(0, 1fr);
  }

  .contest-hero__countdown {
    align-self: stretch;
  }

  .contest-hero__actions {
    width: 100%;
  }

  .contest-hero__actions :deep(.p-button),
  .contest-hero__actions .login-link {
    flex: 1 1 auto;
  }

  .contest-hero__actions :deep(.p-button) {
    min-height: 40px;
  }
}
</style>
