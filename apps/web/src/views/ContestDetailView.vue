<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from 'primevue/button'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import Message from 'primevue/message'
import Password from 'primevue/password'
import Tab from 'primevue/tab'
import TabList from 'primevue/tablist'
import TabPanel from 'primevue/tabpanel'
import TabPanels from 'primevue/tabpanels'
import Tabs from 'primevue/tabs'
import Textarea from 'primevue/textarea'
import { useConfirm } from 'primevue/useconfirm'
import { useToast } from 'primevue/usetoast'

import {
  cloneContest,
  createAnnouncement,
  deleteAnnouncement,
  deleteContest,
  getContest,
  listAnnouncements,
  listContestParticipants,
  registerContest,
  updateAnnouncement,
} from '@/api/contests'
import { ApiError } from '@/api/http'
import type { AnnouncementItem, ContestDetail, ContestParticipant } from '@/api/types'
import ContestAnnouncementCard from '@/components/contest/ContestAnnouncementCard.vue'
import ContestHero from '@/components/contest/ContestHero.vue'
import ContestProblemList from '@/components/contest/ContestProblemList.vue'
import ContestRanklist from '@/components/ContestRanklist.vue'
import MarkdownView from '@/components/MarkdownView.vue'
import ContestSimilarityPanel from '@/components/contest/similarity/ContestSimilarityPanel.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppFormField from '@/components/ui/AppFormField.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { PERM } from '@/permissions'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/theme/theme'
import { formatDateTime } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToast()
const confirm = useConfirm()
const { isDark } = useTheme()
const contestId = computed(() => Number(route.params.id))

const contest = ref<ContestDetail | null>(null)
const announcements = ref<AnnouncementItem[]>([])
const loading = ref(false)
const error = ref('')
const tab = ref('problems')

const registerDialog = ref(false)
const registerForm = ref({ password: '', inviteCode: '' })
const registering = ref(false)

const participantsDialog = ref(false)
const participants = ref<ContestParticipant[]>([])
const participantsLoading = ref(false)

const announcementDialog = ref(false)
const editingAnnouncement = ref<AnnouncementItem | null>(null)
const announcementForm = ref({ title: '', contentMd: '' })
const savingAnnouncement = ref(false)

const cloneDialog = ref(false)
const cloneTitle = ref('')
const cloneError = ref('')
const cloning = ref(false)

const refreshTick = ref(0)
const serverSkew = ref(0)
const refreshError = ref('')
let latest = 0
let source: EventSource | null = null
let reloadTimer: number | undefined
let syncTimer: number | undefined

const canReadParticipants = computed(() => auth.can(PERM.contest.participant.read))
const canEdit = computed(() => auth.can(PERM.contest.update))
const canClone = computed(() => auth.can(PERM.contest.create))
const canDelete = computed(() => auth.can(PERM.contest.delete))
const canManageAnnouncements = computed(() => auth.can(PERM.contest.announcement.manage))
const canTestSubmit = computed(() => auth.can(PERM.contest.update))
const canManageSimilarity = computed(() => auth.can(PERM.contest.update))
const isLoggedIn = computed(() => auth.isLoggedIn)
const loginTo = computed(() => ({
  name: 'login',
  query: { redirect: route.fullPath },
}))
const canSubmit = computed(
  () => contest.value?.status === 'running' && (contest.value.registered || canTestSubmit.value),
)
const canRegister = computed(() => {
  const current = contest.value
  return (
    Boolean(current) &&
    isLoggedIn.value &&
    !current!.registered &&
    !canTestSubmit.value &&
    current!.status !== 'ended'
  )
})
const problemsEmptyText = computed(() => {
  const status = contest.value?.status
  if (status === 'upcoming') return '题目将在比赛开始后公布。'
  if (status === 'ended') return '本场比赛没有公开题目。'
  return '暂无题目。'
})
const isEnded = computed(() => contest.value?.status === 'ended')

async function loadAnnouncements() {
  announcements.value = await listAnnouncements(contestId.value).catch(() => [])
}

async function loadContest(background = false) {
  const seq = ++latest
  if (!background) {
    loading.value = true
    error.value = ''
  } else {
    refreshError.value = ''
  }
  try {
    const data = await getContest(contestId.value)
    if (seq !== latest) return
    contest.value = data
    serverSkew.value = new Date(data.serverTime).getTime() - Date.now()
    if (!background) void loadAnnouncements()
  } catch (e) {
    if (seq !== latest) return
    const message =
      e instanceof ApiError && e.code === 40400 ? '比赛不存在或无权访问' : '加载比赛失败'
    if (contest.value) refreshError.value = '刷新失败，稍后将自动重试'
    else error.value = message
  } finally {
    if (seq === latest && !background) loading.value = false
  }
}

function onCountdownPhaseChange() {
  refreshTick.value++
  void loadContest(true)
}

function scheduleRefresh() {
  if (reloadTimer !== undefined) return
  reloadTimer = window.setTimeout(() => {
    reloadTimer = undefined
    refreshTick.value++
    void loadContest(true)
  }, 300)
}

function connectStream() {
  if (typeof EventSource === 'undefined') return
  source = new EventSource('/api/submissions/stream')
  source.onopen = scheduleRefresh
  source.onmessage = scheduleRefresh
}

onMounted(() => {
  void loadContest()
  syncTimer = window.setInterval(scheduleRefresh, 30000)
  connectStream()
})
onBeforeUnmount(() => {
  source?.close()
  if (reloadTimer !== undefined) window.clearTimeout(reloadTimer)
  if (syncTimer !== undefined) window.clearInterval(syncTimer)
})

function doRegister() {
  if (!contest.value) return
  if (contest.value.registerType === 'open') {
    void sendRegister({})
    return
  }
  registerForm.value = { password: '', inviteCode: '' }
  registerDialog.value = true
}

function resetRegister() {
  registerForm.value = { password: '', inviteCode: '' }
}

async function sendRegister(input: { password?: string; inviteCode?: string }) {
  if (!contest.value) return
  registering.value = true
  try {
    await registerContest(contest.value.id, input)
    toast.add({ severity: 'success', summary: '报名成功', life: 3000 })
    registerDialog.value = false
    refreshTick.value++
    await loadContest(true)
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '报名失败',
      detail: e instanceof ApiError ? e.message : '报名失败',
      life: 4000,
    })
  } finally {
    registering.value = false
  }
}

function openSubmit(problemId: number) {
  void router.push({
    name: 'problem-submit',
    params: { id: problemId },
    query: { contestId: String(contestId.value) },
  })
}

function openEdit() {
  if (!contest.value) return
  void router.push({ name: 'contest-edit', params: { id: contest.value.id } })
}

async function openParticipants() {
  participantsDialog.value = true
  participantsLoading.value = true
  try {
    participants.value = await listContestParticipants(contestId.value)
  } catch {
    participants.value = []
  } finally {
    participantsLoading.value = false
  }
}

function openClone() {
  if (!contest.value) return
  cloneTitle.value = `${contest.value.title}（副本）`
  cloneError.value = ''
  cloneDialog.value = true
}

function resetClone() {
  cloneTitle.value = ''
  cloneError.value = ''
}

async function submitClone() {
  if (!contest.value) return
  const title = cloneTitle.value.trim()
  if (!title) {
    cloneError.value = '请输入比赛标题'
    return
  }

  cloning.value = true
  cloneError.value = ''
  try {
    const created = await cloneContest(contest.value.id, { title })
    toast.add({ severity: 'success', summary: '比赛已克隆', life: 3000 })
    cloneDialog.value = false
    await router.push({ name: 'contest-edit', params: { id: created.id } })
  } catch (e) {
    cloneError.value = e instanceof ApiError ? e.message : '克隆失败'
    toast.add({
      severity: 'error',
      summary: '克隆失败',
      detail: cloneError.value,
      life: 4000,
    })
  } finally {
    cloning.value = false
  }
}

function removeContest() {
  confirm.require({
    header: '删除比赛',
    message: '确定删除这场比赛吗？',
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: '删除',
    rejectLabel: '取消',
    acceptProps: { severity: 'danger' },
    rejectProps: { severity: 'secondary', outlined: true },
    accept: () => {
      void doRemoveContest()
    },
  })
}

async function doRemoveContest() {
  if (!contest.value) return
  try {
    await deleteContest(contest.value.id)
    toast.add({ severity: 'success', summary: '已删除', life: 3000 })
    await router.push({ name: 'contests' })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '删除失败',
      detail: e instanceof ApiError ? e.message : '删除失败',
      life: 4000,
    })
  }
}

function openAnnouncement(item?: AnnouncementItem) {
  editingAnnouncement.value = item ?? null
  announcementForm.value = {
    title: item?.title ?? '',
    contentMd: item?.contentMd ?? '',
  }
  announcementDialog.value = true
}

async function saveAnnouncement() {
  if (!contest.value) return
  savingAnnouncement.value = true
  try {
    const input = {
      title: announcementForm.value.title,
      contentMd: announcementForm.value.contentMd,
    }
    if (editingAnnouncement.value) {
      await updateAnnouncement(contest.value.id, editingAnnouncement.value.id, input)
    } else {
      await createAnnouncement(contest.value.id, input)
    }
    toast.add({ severity: 'success', summary: '公告已保存', life: 3000 })
    announcementDialog.value = false
    await loadAnnouncements()
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '保存公告失败',
      detail: e instanceof ApiError ? e.message : '保存公告失败',
      life: 4000,
    })
  } finally {
    savingAnnouncement.value = false
  }
}

function removeAnnouncement(item: AnnouncementItem) {
  confirm.require({
    header: '删除公告',
    message: `删除公告「${item.title}」？`,
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: '删除',
    rejectLabel: '取消',
    acceptProps: { severity: 'danger' },
    rejectProps: { severity: 'secondary', outlined: true },
    accept: () => {
      void doRemoveAnnouncement(item)
    },
  })
}

async function doRemoveAnnouncement(item: AnnouncementItem) {
  if (!contest.value) return
  try {
    await deleteAnnouncement(contest.value.id, item.id)
    await loadAnnouncements()
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '删除公告失败',
      detail: e instanceof ApiError ? e.message : '删除公告失败',
      life: 4000,
    })
  }
}
</script>

<template>
  <div class="contest-detail">
    <AppSurface v-if="error && !contest" padding="lg" class="state-surface">
      <AppErrorState :description="error" retry-label="重新加载" @retry="loadContest" />
      <RouterLink :to="{ name: 'contests' }" class="back-link">
        <Button label="返回比赛列表" icon="pi pi-arrow-left" text />
      </RouterLink>
    </AppSurface>

    <AppLoadingState v-else-if="loading && !contest" label="正在加载比赛" />

    <template v-else-if="contest">
      <Message v-if="refreshError" severity="warn" :closable="false" class="refresh-banner">
        {{ refreshError }}
      </Message>

      <ContestHero
        :contest="contest"
        :server-skew-ms="serverSkew"
        :can-register="canRegister"
        :is-logged-in="isLoggedIn"
        :can-read-participants="canReadParticipants"
        :can-edit="canEdit"
        :can-clone="canClone"
        :can-delete="canDelete"
        :login-to="loginTo"
        @register="doRegister"
        @participants="openParticipants"
        @edit="openEdit"
        @clone="openClone"
        @remove="removeContest"
        @phase-change="onCountdownPhaseChange"
      />

      <AppSurface v-if="contest.descriptionMd" padding="lg" class="description-surface">
        <h2 class="description-title">
          <i class="pi pi-info-circle" aria-hidden="true" />
          比赛说明
        </h2>
        <div class="description-body">
          <MarkdownView :source="contest.descriptionMd" :theme="isDark ? 'dark' : 'light'" />
        </div>
      </AppSurface>

      <AppSurface padding="lg" class="content-surface">
        <Tabs v-model:value="tab" lazy class="contest-tabs">
          <TabList>
            <Tab value="problems">题目</Tab>
            <Tab value="ranklist">榜单</Tab>
            <Tab value="announcements">公告</Tab>
            <Tab v-if="isEnded && canManageSimilarity" value="similarity">查重</Tab>
          </TabList>
          <TabPanels>
            <TabPanel value="problems">
              <AppEmptyState
                v-if="!contest.problems.length"
                icon="pi pi-list"
                title="暂无题目"
                :description="problemsEmptyText"
                class="problems-empty"
              />
              <ContestProblemList
                v-else
                :contest-id="contest.id"
                :problems="contest.problems"
                :is-ended="isEnded"
                :can-submit="canSubmit"
                @submit="openSubmit"
              />
            </TabPanel>

            <TabPanel value="ranklist">
              <ContestRanklist :contest-id="contest.id" :refresh-tick="refreshTick" />
            </TabPanel>

            <TabPanel value="announcements">
              <div class="announcement-head">
                <div>
                  <h2 class="announcement-heading">比赛公告</h2>
                  <p class="announcement-subtitle">赛程提醒与重要通知</p>
                </div>
                <Button
                  v-if="canManageAnnouncements"
                  label="发布公告"
                  icon="pi pi-megaphone"
                  size="small"
                  @click="openAnnouncement()"
                />
              </div>
              <AppEmptyState
                v-if="!announcements.length"
                icon="pi pi-megaphone"
                title="暂无公告"
                description="比赛相关通知会显示在这里。"
              />
              <div v-else class="announcement-list">
                <ContestAnnouncementCard
                  v-for="item in announcements"
                  :key="item.id"
                  :item="item"
                  :editable="canManageAnnouncements"
                  :theme="isDark ? 'dark' : 'light'"
                  @edit="openAnnouncement"
                  @remove="removeAnnouncement"
                />
              </div>
            </TabPanel>

            <TabPanel v-if="isEnded && canManageSimilarity" value="similarity">
              <ContestSimilarityPanel :contest-id="contest.id" />
            </TabPanel>
          </TabPanels>
        </Tabs>
      </AppSurface>
    </template>

    <Dialog
      v-model:visible="registerDialog"
      header="报名比赛"
      modal
      :draggable="false"
      :style="{ width: 'min(92vw, 420px)' }"
      @hide="resetRegister"
    >
      <div class="dialog-form">
        <AppFormField v-if="contest?.registerType === 'password'" label="比赛密码" required>
          <Password
            v-model="registerForm.password"
            :feedback="false"
            toggle-mask
            fluid
            input-id="register-password"
            placeholder="请输入比赛密码"
          />
        </AppFormField>
        <AppFormField v-if="contest?.registerType === 'invite'" label="邀请码" required>
          <InputText v-model="registerForm.inviteCode" fluid input-id="register-invite" />
        </AppFormField>
      </div>
      <template #footer>
        <Button label="取消" severity="secondary" text @click="registerDialog = false" />
        <Button
          label="报名"
          icon="pi pi-user-plus"
          :loading="registering"
          class="register-submit"
          @click="sendRegister(registerForm)"
        />
      </template>
    </Dialog>

    <Dialog
      v-model:visible="participantsDialog"
      header="报名用户"
      modal
      :draggable="false"
      :style="{ width: 'min(92vw, 520px)' }"
    >
      <AppLoadingState v-if="participantsLoading" label="正在加载报名用户" />
      <DataTable
        v-else
        :value="participants"
        data-key="userId"
        size="small"
        responsive-layout="scroll"
        class="participants-table"
      >
        <Column header="用户" style="min-width: 140px">
          <template #body="{ data }">
            {{ data.nickname || data.username }}
          </template>
        </Column>
        <Column header="报名时间" style="min-width: 160px">
          <template #body="{ data }">{{ formatDateTime(data.registerTime) }}</template>
        </Column>
        <template #empty>
          <AppEmptyState icon="pi pi-users" title="暂无报名用户" />
        </template>
      </DataTable>
      <template #footer>
        <Button label="关闭" severity="secondary" text @click="participantsDialog = false" />
      </template>
    </Dialog>

    <Dialog
      v-model:visible="announcementDialog"
      :header="editingAnnouncement ? '编辑公告' : '发布公告'"
      modal
      :draggable="false"
      :style="{ width: 'min(92vw, 620px)' }"
    >
      <div class="dialog-form">
        <AppFormField label="标题" required :hint="`${announcementForm.title.length}/100`">
          <InputText
            v-model="announcementForm.title"
            maxlength="100"
            fluid
            input-id="announcement-title"
          />
        </AppFormField>
        <AppFormField label="内容" required>
          <Textarea
            v-model="announcementForm.contentMd"
            rows="10"
            fluid
            placeholder="支持 Markdown"
            input-id="announcement-content"
          />
        </AppFormField>
      </div>
      <template #footer>
        <Button label="取消" severity="secondary" text @click="announcementDialog = false" />
        <Button
          label="保存"
          icon="pi pi-check"
          :loading="savingAnnouncement"
          class="announcement-submit"
          @click="saveAnnouncement"
        />
      </template>
    </Dialog>

    <Dialog
      v-model:visible="cloneDialog"
      header="克隆比赛"
      modal
      :draggable="false"
      :style="{ width: 'min(92vw, 420px)' }"
      @hide="resetClone"
    >
      <AppFormField label="新比赛标题" :error="cloneError" required>
        <InputText
          v-model="cloneTitle"
          fluid
          input-id="clone-title"
          :invalid="Boolean(cloneError)"
          @update:model-value="cloneError = ''"
        />
      </AppFormField>
      <template #footer>
        <Button label="取消" severity="secondary" text @click="cloneDialog = false" />
        <Button
          label="克隆"
          icon="pi pi-copy"
          :loading="cloning"
          class="clone-submit"
          @click="submitClone"
        />
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
.contest-detail {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-5);
  max-width: var(--kapoj-content-max);
}

.state-surface {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  align-items: flex-start;
}

.back-link {
  color: var(--kapoj-primary);
  font-size: 0.875rem;
}

.refresh-banner {
  margin: 0;
}

.description-surface {
  display: flex;
  flex-direction: column;
  gap: 12px;
  border-radius: var(--kapoj-radius-xl);
  border-left: 3px solid color-mix(in srgb, var(--kapoj-primary) 55%, var(--kapoj-border));
}

.description-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  color: var(--kapoj-text);
  font-size: 16px;
  font-weight: 650;
}

.description-title .pi {
  color: var(--kapoj-primary);
  font-size: 15px;
}

.description-body {
  color: var(--kapoj-text-secondary);
  line-height: 1.75;
  overflow-wrap: anywhere;
}

.content-surface {
  min-width: 0;
  border-radius: var(--kapoj-radius-xl);
}

.contest-tabs :deep(.p-tablist) {
  background: transparent;
  border-bottom: 1px solid var(--kapoj-border);
}

.contest-tabs :deep(.p-tablist-content) {
  overflow-x: auto;
  scrollbar-width: none;
}

.contest-tabs :deep(.p-tablist-content::-webkit-scrollbar) {
  display: none;
}

.contest-tabs :deep(.p-tablist-tab-list) {
  border-bottom: 0;
  background: transparent;
}

.contest-tabs :deep(.p-tab) {
  padding: 10px 4px;
  margin-right: 22px;
  color: var(--kapoj-text-secondary);
  font-size: 14px;
  font-weight: 600;
  white-space: nowrap;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  transition:
    color var(--kapoj-transition),
    border-color var(--kapoj-transition);
}

.contest-tabs :deep(.p-tab:hover) {
  color: var(--kapoj-text);
  background: transparent;
}

.contest-tabs :deep(.p-tab[data-p-active='true']),
.contest-tabs :deep(.p-tab.p-tab-active) {
  color: var(--kapoj-primary);
  border-bottom-color: var(--kapoj-primary);
}

.contest-tabs :deep(.p-tablist-active-bar) {
  background: var(--kapoj-primary);
}

.contest-tabs :deep(.p-tabpanels) {
  padding: 18px 0 0;
  background: transparent;
}

.contest-tabs :deep(.p-tabpanel) {
  padding: 0;
}

.problems-empty {
  padding: var(--kapoj-space-5) var(--kapoj-space-3);
}

.participants-table {
  overflow: hidden;
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.participants-table :deep(.p-datatable-thead > tr > th) {
  padding: 8px var(--kapoj-space-3);
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  background: var(--kapoj-bg-elevated);
  border-color: var(--kapoj-border);
}

.participants-table :deep(.p-datatable-tbody > tr > td) {
  padding: 8px var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  border-color: var(--kapoj-border);
}

.announcement-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px 16px;
  margin-bottom: 14px;
}

.announcement-heading {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 16px;
  font-weight: 650;
}

.announcement-subtitle {
  margin: 2px 0 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.announcement-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.dialog-form {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

@media (max-width: 700px) {
  .contest-detail {
    gap: var(--kapoj-space-4);
  }

  .contest-tabs :deep(.p-tab) {
    margin-right: 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .contest-tabs :deep(.p-tab) {
    transition: none;
  }
}
</style>
