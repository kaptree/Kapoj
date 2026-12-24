import { languageLabel, type CodeSubmissionLanguage } from './submission'

export const CODE_TEMPLATE_LANGUAGES: readonly CodeSubmissionLanguage[] = [
  'c',
  'cpp',
  'python3',
  'java',
  'go',
]

export const MAX_CODE_TEMPLATE_BYTES = 16 * 1024
export const MAX_CODE_TEMPLATES_TOTAL_BYTES = 64 * 1024

export const DEFAULT_CODE_TEMPLATES: Record<CodeSubmissionLanguage, string> = {
  c: '#include <stdio.h>\n\nint main() {\n    // 在此编写代码\n    return 0;\n}\n',
  cpp: '#include <iostream>\n\nint main() {\n    // 在此编写代码\n    return 0;\n}\n',
  python3: '# 在此编写代码\n',
  java: 'public class Main {\n    public static void main(String[] args) {\n        // 在此编写代码\n    }\n}\n',
  go: 'package main\n\nimport "fmt"\n\nfunc main() {\n    // 在此编写代码\n    _ = fmt.Print\n}\n',
}

export function isCodeSubmissionLanguage(value: unknown): value is CodeSubmissionLanguage {
  return typeof value === 'string' && (CODE_TEMPLATE_LANGUAGES as readonly string[]).includes(value)
}

export function templateByteLength(value: string): number {
  return new TextEncoder().encode(value).length
}

/** Only templates differing from the built-in defaults are persisted. */
export function customCodeTemplates(
  templates: Record<CodeSubmissionLanguage, string>,
): Record<string, string> {
  const out: Record<string, string> = {}
  for (const lang of CODE_TEMPLATE_LANGUAGES) {
    const value = templates[lang] ?? ''
    if (value !== '' && value !== DEFAULT_CODE_TEMPLATES[lang]) out[lang] = value
  }
  return out
}

export function mergeCodeTemplates(
  custom: Record<string, string> | null | undefined,
): Record<CodeSubmissionLanguage, string> {
  const merged: Record<CodeSubmissionLanguage, string> = { ...DEFAULT_CODE_TEMPLATES }
  if (!custom) return merged
  for (const lang of CODE_TEMPLATE_LANGUAGES) {
    const value = custom[lang]
    if (typeof value === 'string' && value !== '') merged[lang] = value
  }
  return merged
}

/** Returns an empty string when valid, otherwise a user-facing error message. */
export function validateCodeTemplates(templates: Record<CodeSubmissionLanguage, string>): string {
  const custom = customCodeTemplates(templates)
  let total = 0
  for (const lang of CODE_TEMPLATE_LANGUAGES) {
    const value = custom[lang]
    if (!value) continue
    const bytes = templateByteLength(value)
    if (bytes > MAX_CODE_TEMPLATE_BYTES) {
      return `${languageLabel(lang)} 代码模板不能超过 16 KiB`
    }
    total += bytes
  }
  if (total > MAX_CODE_TEMPLATES_TOTAL_BYTES) {
    return '代码模板总大小不能超过 64 KiB'
  }
  return ''
}
