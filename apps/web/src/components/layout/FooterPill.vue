<script setup lang="ts">
import { RouterLink } from 'vue-router'

withDefaults(
  defineProps<{
    label: string
    to?: string
    href?: string
    icon?: string
    tone?: 'default' | 'version' | 'github'
  }>(),
  {
    to: '',
    href: '',
    icon: '',
    tone: 'default',
  },
)
</script>

<template>
  <RouterLink v-if="to" :to="to" class="footer-pill" :class="`footer-pill--${tone}`">
    <span v-if="icon" class="footer-pill__icon" aria-hidden="true">
      <i :class="icon" />
    </span>
    <span class="footer-pill__label">{{ label }}</span>
  </RouterLink>

  <a
    v-else-if="href"
    :href="href"
    target="_blank"
    rel="noopener noreferrer"
    class="footer-pill"
    :class="`footer-pill--${tone}`"
  >
    <span v-if="icon" class="footer-pill__icon" aria-hidden="true">
      <i :class="icon" />
    </span>
    <span class="footer-pill__label">{{ label }}</span>
  </a>

  <span v-else class="footer-pill" :class="`footer-pill--${tone}`">
    <span v-if="icon" class="footer-pill__icon" aria-hidden="true">
      <i :class="icon" />
    </span>
    <span class="footer-pill__label">{{ label }}</span>
  </span>
</template>

<style scoped>
.footer-pill {
  display: inline-flex;
  gap: 7px;
  align-items: center;
  padding: 7px 12px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  line-height: 1;
  text-decoration: none;
  background: color-mix(in srgb, var(--kapoj-surface-raised) 82%, transparent);
  border: 1px solid var(--kapoj-border);
  border-radius: 999px;
  transition:
    color var(--kapoj-transition),
    background var(--kapoj-transition),
    border-color var(--kapoj-transition),
    box-shadow var(--kapoj-transition),
    transform var(--kapoj-transition);
}

.footer-pill:hover {
  color: var(--kapoj-text);
  text-decoration: none;
  background: var(--kapoj-surface-hover);
  border-color: color-mix(in srgb, var(--kapoj-brand) 42%, var(--kapoj-border));
  box-shadow: 0 4px 16px color-mix(in srgb, var(--kapoj-primary) 10%, transparent);
  transform: translateY(-1px);
}

.footer-pill:focus-visible {
  outline: 2px solid var(--kapoj-border-focus);
  outline-offset: 2px;
}

.footer-pill__icon {
  display: inline-flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  color: var(--kapoj-primary);
  font-size: 12px;
  background: var(--kapoj-primary-soft);
  border-radius: 50%;
}

.footer-pill__label {
  white-space: nowrap;
}

.footer-pill--version {
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  letter-spacing: 0.06em;
  background: color-mix(in srgb, var(--kapoj-primary-soft) 65%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-brand) 24%, transparent);
}

.footer-pill--version .footer-pill__icon {
  width: auto;
  height: auto;
  background: transparent;
}

.footer-pill--github {
  color: var(--kapoj-text-secondary);
}

.footer-pill--github:hover {
  color: var(--kapoj-text);
}

.footer-pill--github .footer-pill__icon {
  color: var(--kapoj-text);
  background: color-mix(in srgb, var(--kapoj-text-secondary) 14%, transparent);
}

@media (max-width: 640px) {
  .footer-pill {
    gap: 5px;
    padding: 6px 9px;
    font-size: 11px;
  }

  .footer-pill__icon {
    width: 16px;
    height: 16px;
    font-size: 11px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .footer-pill {
    transition: none;
  }

  .footer-pill:hover {
    transform: none;
  }
}
</style>
