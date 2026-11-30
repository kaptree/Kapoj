# Achievement Card Visual Refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Restyle the 200 achievement cards into a minimal terminal-instrument visual without changing data or behavior.

**Architecture:** Keep the existing page/filter/data flow. Replace only the card markup and scoped CSS: a compact header with category icon, mono code and minimal status; a three-part meta row; a 3px custom progress track instead of PrimeVue ProgressBar. Tier colors become small accents, not filled tags.

**Tech Stack:** Vue 3 `<script setup>`, PrimeVue, scoped CSS, Vitest + Vue Test Utils.

**Spec:** `docs/superpowers/specs/2026-11-30-achievement-card-visual-design.md`

## Global Constraints

- No new image assets or dependencies.
- No API, backend, achievement-definition or filter behavior changes.
- Keep exactly 200 cards and existing filters/search/login/error states.
- Tier colors: bronze `#cd7f32`, silver `#94a3b8`, gold `#eab308`, platinum `#38bdf8`, diamond `#c084fc`.
- Both dark and light themes must use existing `--kapoj-*` tokens.
- Status, tier and progress must have text; color is never the only signal.

## Review Focus

- `available=false` must show `暂无数据` and an empty track, never `0 / target` or 100%.
- `lte` progress still renders reverse percentage and `current / ≤ target`.
- Unlocked cards show the unlock time and keep progress hidden.
- Long Chinese descriptions must clamp without breaking card height.
- 375px layout must remain one column with no horizontal overflow.

---

### Task 1: Restyle achievement cards

**Files:**
- Modify: `apps/web/src/views/AchievementsView.vue`
- Test: `apps/web/src/views/AchievementsView.spec.ts`

**Interfaces:**
- Consumes: `AchievementItem`, `AchievementProgress`, `progressPercent(progress)`, `progressText(progress)`.
- Produces: card DOM classes `.achievement-card`, `.card-top`, `.card-ref`, `.status.is-on`, `.tier-dot`, `.reward`, `.progress-fill`, `.progress-value`.

- [ ] **Step 1: Update the failing visual assertions**

In the first test, replace the old tier-tag/reward assertions with:

```ts
expect(wrapper.findAll('.achievement-card')).toHaveLength(200)
expect(wrapper.findAll('.achievement-card.is-unlocked')).toHaveLength(3)
expect(wrapper.find('.category-icon.pi-flag').exists()).toBe(true)
expect(wrapper.find('.achievement-card.tier-bronze .tier-dot').exists()).toBe(true)
expect(wrapper.find('.achievement-card.is-unlocked .status.is-on').text()).toContain('UNLOCKED')
expect(wrapper.find('.achievement-card:not(.is-unlocked) .status').text()).toContain('LOCKED')
expect(wrapper.find('.card-ref').text()).toBe('achievement.1')
expect(wrapper.find('.reward').text()).toContain('+2')
expect(wrapper.text()).toContain('2026/1/1')
```

In the `lte` test, replace `findComponent(ProgressBar)` with:

```ts
const fill = wrapper.find('.progress-fill')
expect(fill.attributes('style')).toContain('width: 50%')
```

In the no-data test, replace the ProgressBar assertion with:

```ts
expect(wrapper.find('.progress-value').text()).toBe('暂无数据')
expect(wrapper.find('.progress-fill').attributes('style')).toContain('width: 0%')
```

Remove the unused `ProgressBar` import.

- [ ] **Step 2: Run the test to verify it fails**

Run: `corepack pnpm --filter web exec vitest run src/views/AchievementsView.spec.ts`

Expected: FAIL because the new card classes/DOM do not exist yet.

- [ ] **Step 3: Implement the card markup**

Replace the card content inside `AppSurface` with this structure, keeping the existing `v-for`, `:key`, `as="article"`, `padding="md"` and classes:

```vue
<div class="card-top">
  <span class="achievement-icon" :aria-label="`成就分类：${item.categoryName}`">
    <i :class="[item.icon, 'category-icon']" aria-hidden="true" />
  </span>
  <span class="card-ref">{{ item.code }}</span>
  <span class="status" :class="{ 'is-on': item.unlocked }">
    <i class="status-dot" aria-hidden="true" />
    {{ item.unlocked ? 'UNLOCKED' : 'LOCKED' }}
  </span>
</div>

<div class="card-copy">
  <h2 class="achievement-name">{{ item.name }}</h2>
  <p class="achievement-desc">{{ item.description || '暂无描述' }}</p>
</div>

<div class="card-meta">
  <span class="achievement-category">{{ item.categoryName }}</span>
  <span class="tier"><i class="tier-dot" aria-hidden="true" />{{ item.tierName }}</span>
  <span class="reward"><span aria-hidden="true">◆</span> +{{ formatCoins(item.rewardCoins) }}</span>
</div>

<div v-if="item.unlocked" class="card-footer unlocked-at">
  <span class="foot-label">UNLOCKED AT</span>
  <span class="foot-value">{{ item.unlockedAt ? formatDateTime(item.unlockedAt) : '—' }}</span>
</div>
<div v-else class="card-footer progress-item" :class="{ 'is-done': item.progress.done, 'is-empty': !item.progress.available }">
  <div class="progress-label">
    <span class="progress-name">{{ item.progress.label }}</span>
    <span class="progress-value">{{ progressText(item.progress) }}</span>
  </div>
  <div class="progress-track">
    <span class="progress-fill" :style="{ width: `${progressPercent(item.progress)}%` }" />
  </div>
</div>
```

Add the tier class to the card: `:class="[`tier-${item.tier}`, { 'is-unlocked': item.unlocked }]"`.

- [ ] **Step 4: Implement the terminal-instrument CSS**

Replace the old card CSS with:

- Card shell: `position: relative; overflow: hidden; gap: var(--kapoj-space-3); padding: var(--kapoj-space-4);` with a 16px grid overlay using `--kapoj-grid-line`, a tier-colored top hairline via `::before`, and a low-opacity radial tint via `::after`.
- Tier classes set `--achievement-tier` to the five spec colors.
- `.card-top`: flex row, 36px icon tile, mono `.card-ref` at 10px with letter spacing, right-aligned `.status` pill.
- `.status`: 9px mono uppercase, 1px border, 999px radius, dot 5px; `.is-on` uses `--kapoj-success`.
- `.card-copy`: 16px semibold title, 12px secondary description clamped to 2 lines.
- `.card-meta`: 11px muted, flex row with hairline top; `.tier-dot` 6px round using `--achievement-tier`; `.reward` ml-auto in warning color, mono.
- `.card-footer`: hairline top, min-height 34px; unlocked footer mono 11px with muted label.
- `.progress-track`: 3px, `--kapoj-bg`, rounded, overflow hidden; `.progress-fill` full height, cyan gradient, width transition; `.is-done` success; `.is-empty` muted/dashed track.
- Hover: translateY(-2px), border-color mix with `--achievement-tier`, and a soft shadow.
- Mobile: single column; reduce card padding if needed.
- `prefers-reduced-motion`: no transform/transition.

Remove the old `.achievement-meta`, `.tier-tag`, `.achievement-reward`, and PrimeVue progressbar deep styles. Keep page-level grid, toolbar, login CTA and empty/error styles.

- [ ] **Step 5: Run the focused test to verify it passes**

Run: `corepack pnpm --filter web exec vitest run src/views/AchievementsView.spec.ts`

Expected: PASS, 8 tests.

- [ ] **Step 6: Run lint and build**

Run: `corepack pnpm --filter web lint && corepack pnpm --filter web build`

Expected: both PASS; only the existing >500 kB chunk warning.

- [ ] **Step 7: Commit**

```bash
git add apps/web/src/views/AchievementsView.vue apps/web/src/views/AchievementsView.spec.ts docs/superpowers/specs/2026-11-30-achievement-card-visual-design.md docs/superpowers/plans/2026-11-30-achievement-card-visual.md
git commit -m "feat(web): restyle achievement cards"
```
