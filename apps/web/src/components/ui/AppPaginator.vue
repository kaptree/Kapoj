<script setup lang="ts">
import Paginator from 'primevue/paginator'
import type { PageState } from 'primevue/paginator'

withDefaults(
  defineProps<{
    first: number
    rows: number
    totalRecords: number
    pageLinkSize?: number
  }>(),
  { pageLinkSize: 5 },
)

const emit = defineEmits<{
  page: [event: PageState]
}>()

const PAGINATOR_TEMPLATE =
  'FirstPageLink PrevPageLink PageLinks NextPageLink LastPageLink CurrentPageReport JumpToPageInput'
const PAGE_REPORT_TEMPLATE = '第 {currentPage}/{totalPages} 页 · 共 {totalRecords} 条 · 跳至'
</script>

<template>
  <Paginator
    class="app-paginator"
    :first="first"
    :rows="rows"
    :total-records="totalRecords"
    :page-link-size="pageLinkSize"
    :template="PAGINATOR_TEMPLATE"
    :current-page-report-template="PAGE_REPORT_TEMPLATE"
    @page="emit('page', $event)"
  />
</template>
