<script setup lang="ts">
import Button from 'primevue/button'

import type { AnnouncementItem } from '@/api/types'
import MarkdownView from '@/components/MarkdownView.vue'
import { formatDateTime } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    item: AnnouncementItem
    editable?: boolean
    theme?: 'dark' | 'light'
  }>(),
  { editable: false, theme: 'dark' },
)

const emit = defineEmits<{
  edit: [item: AnnouncementItem]
  remove: [item: AnnouncementItem]
}>()
</script>

<template>
  <article class="announcement">
    <header class="announcement__head">
      <div class="announcement__heading">
        <span class="announcement__icon" aria-hidden="true">
          <i class="pi pi-megaphone" />
        </span>
        <div class="announcement__titles">
          <h3 class="announcement__title">{{ props.item.title }}</h3>
          <time class="announcement__time num" :datetime="props.item.createdAt">
            {{ formatDateTime(props.item.createdAt) }}
          </time>
        </div>
      </div>
      <div v-if="props.editable" class="announcement__ops">
        <Button
          label="编辑"
          icon="pi pi-pencil"
          severity="secondary"
          text
          size="small"
          @click="emit('edit', props.item)"
        />
        <Button
          label="删除"
          icon="pi pi-trash"
          severity="danger"
          text
          size="small"
          @click="emit('remove', props.item)"
        />
      </div>
    </header>
    <div class="announcement__body">
      <MarkdownView :source="props.item.contentMd" :theme="props.theme" />
    </div>
  </article>
</template>

<style scoped>
.announcement {
  padding: 16px 18px;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-left: 3px solid color-mix(in srgb, var(--kapoj-primary) 55%, var(--kapoj-border));
  border-radius: var(--kapoj-radius-lg);
  box-shadow: var(--kapoj-shadow-xs);
}

.announcement__head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 12px;
}

.announcement__heading {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
}

.announcement__icon {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  color: var(--kapoj-primary);
  font-size: 14px;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 22%, transparent);
  border-radius: var(--kapoj-radius-sm);
}

.announcement__titles {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.announcement__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 15px;
  font-weight: 650;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.announcement__time {
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.announcement__ops {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px;
}

.announcement__ops :deep(.p-button) {
  min-height: 32px;
  font-size: 12px;
}

.announcement__body {
  color: var(--kapoj-text-secondary);
  font-size: 14px;
  line-height: 1.7;
  overflow-wrap: anywhere;
}

@media (max-width: 640px) {
  .announcement {
    padding: 14px;
  }

  .announcement__ops :deep(.p-button) {
    min-height: 40px;
  }
}
</style>
