import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import Select from 'primevue/select'
import Textarea from 'primevue/textarea'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getPreferences, updatePreferences } from '@/api/preferences'
import { ApiError } from '@/api/http'
import { useTheme } from '@/theme/theme'
import { DEFAULT_CODE_TEMPLATES, MAX_CODE_TEMPLATE_BYTES } from '@/utils/codeTemplates'
import PreferencesView from './PreferencesView.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))
const auth = vi.hoisted(() => ({ isLoggedIn: true }))

vi.mock('primevue/usetoast', () => ({ useToast: () => toast }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/api/preferences', () => ({
  getPreferences: vi.fn(),
  updatePreferences: vi.fn(),
}))

async function mountPage() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(PreferencesView, { global: { plugins: [PrimeVue, pinia] } })
  await flushPromises()
  return wrapper
}

function button(wrapper: Awaited<ReturnType<typeof mountPage>>, text: string) {
  const found = wrapper.findAll('button').find((b) => b.text().includes(text))
  expect(found, `button "${text}"`).toBeTruthy()
  return found!
}

beforeEach(() => {
  localStorage.clear()
  toast.add.mockReset()
  auth.isLoggedIn = true
  vi.mocked(getPreferences).mockReset()
  vi.mocked(updatePreferences).mockReset()
  vi.mocked(getPreferences).mockResolvedValue({
    theme: 'dark',
    defaultLanguage: 'cpp',
    codeTemplates: {},
  })
  vi.mocked(updatePreferences).mockImplementation(async (input) => ({
    theme: input.theme,
    defaultLanguage: input.defaultLanguage,
    codeTemplates: input.codeTemplates ?? {},
  }))
})

describe('PreferencesView', () => {
  it('loads preferences and saves theme, default language and custom templates', async () => {
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('偏好设置')
    expect(wrapper.find('[data-test="default-language"]').exists()).toBe(true)
    expect(wrapper.findComponent(Select).props('modelValue')).toBe('cpp')

    await wrapper.find('[data-test="theme-light"]').trigger('click')
    expect(useTheme().theme.value).toBe('light')

    wrapper.findComponent(Select).vm.$emit('update:modelValue', 'python3')
    await wrapper.find('[data-test="template-tab-python3"]').trigger('click')
    await wrapper.findComponent(Textarea).setValue('print("custom")\n')

    await button(wrapper, '保存偏好').trigger('click')
    await flushPromises()

    expect(updatePreferences).toHaveBeenCalledWith({
      theme: 'light',
      defaultLanguage: 'python3',
      codeTemplates: { python3: 'print("custom")\n' },
    })
    expect(toast.add).toHaveBeenCalledWith(expect.objectContaining({ severity: 'success' }))
  })

  it('restores the default template for the active language', async () => {
    const wrapper = await mountPage()

    await wrapper.find('[data-test="template-tab-cpp"]').trigger('click')
    await wrapper.findComponent(Textarea).setValue('// edited')
    await wrapper.find('[data-test="reset-template"]').trigger('click')

    expect(wrapper.findComponent(Textarea).props('modelValue') as string).toBe(
      DEFAULT_CODE_TEMPLATES.cpp,
    )
  })

  it('blocks saving when a template exceeds the size limit', async () => {
    const wrapper = await mountPage()
    await wrapper.find('[data-test="template-tab-cpp"]').trigger('click')
    await wrapper.findComponent(Textarea).setValue('a'.repeat(MAX_CODE_TEMPLATE_BYTES + 1))
    await button(wrapper, '保存偏好').trigger('click')
    await flushPromises()

    expect(updatePreferences).not.toHaveBeenCalled()
    expect(toast.add).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', detail: expect.stringContaining('16 KiB') }),
    )
  })

  it('shows a load error with retry', async () => {
    vi.mocked(getPreferences).mockRejectedValue(new ApiError(500, 50000, '服务器错误'))
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('服务器错误')
    expect(wrapper.text()).toContain('重试')
  })

  it('shows a toast when saving fails', async () => {
    vi.mocked(updatePreferences).mockRejectedValue(new ApiError(400, 40001, '主题非法'))
    const wrapper = await mountPage()
    await button(wrapper, '保存偏好').trigger('click')
    await flushPromises()

    expect(toast.add).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', detail: '主题非法' }),
    )
  })
})
