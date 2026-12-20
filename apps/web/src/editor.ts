import { basicSetup } from 'codemirror'
import { indentWithTab } from '@codemirror/commands'
import { indentUnit } from '@codemirror/language'
import { Compartment, EditorState, type Extension } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { oneDark } from '@codemirror/theme-one-dark'
import { cpp } from '@codemirror/lang-cpp'
import { python } from '@codemirror/lang-python'
import { java } from '@codemirror/lang-java'
import { go } from '@codemirror/lang-go'

import { utf8Offset } from '@/utils/text'

export type EditorTheme = 'dark' | 'light'

export interface CodeEditorHandle {
  getValue(): string
  setValue(value: string): void
  getCursorByteOffset(): number
  insertAtCursor(text: string): void
  setLanguage(language: string): void
  setFontSize(fontSize: number): void
  setTheme(theme: EditorTheme): void
  focus(): void
  destroy(): void
}

export interface CodeEditorOptions {
  value: string
  language?: string
  readonly?: boolean
  fontSize?: number
  theme?: EditorTheme
  onChange: (value: string) => void
}

/** Maps an editor language id to its syntax extension. */
function languageExtension(language: string | undefined): Extension {
  switch (language) {
    case 'cpp':
    case 'c':
      return cpp()
    case 'python':
      return python()
    case 'java':
      return java()
    case 'go':
      return go()
    default:
      return []
  }
}

function baseTheme(fontSize: number): Extension {
  return EditorView.theme({
    '&': { height: '100%', fontSize: `${fontSize}px` },
    '.cm-scroller': { fontFamily: 'var(--kapoj-font-mono)' },
    '&.cm-focused': { outline: 'none' },
  })
}

function lightTheme(): Extension {
  return EditorView.theme(
    {
      '&': { color: '#172b4d', backgroundColor: '#ffffff' },
      '.cm-content': { caretColor: '#0797a6' },
      '.cm-gutters': {
        color: '#7c8da3',
        backgroundColor: '#f8fafc',
        borderRight: '1px solid #dfe7ef',
      },
      '.cm-activeLine': { backgroundColor: '#f1f5f9' },
      '.cm-activeLineGutter': { backgroundColor: '#eaf7f8' },
      '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': {
        backgroundColor: '#cdeef2',
      },
      '.cm-matchingBracket': { backgroundColor: '#d2f5f8', outline: '1px solid #0797a6' },
    },
    { dark: false },
  )
}

function themeExtension(theme: EditorTheme): Extension {
  return theme === 'light' ? lightTheme() : oneDark
}

export function createCodeEditor(host: HTMLElement, opts: CodeEditorOptions): CodeEditorHandle {
  const languageCompartment = new Compartment()
  const fontSizeCompartment = new Compartment()
  const themeCompartment = new Compartment()
  let fontSize = opts.fontSize ?? 14
  let theme: EditorTheme = opts.theme ?? 'dark'

  const state = EditorState.create({
    doc: opts.value,
    extensions: [
      basicSetup,
      keymap.of([indentWithTab]),
      indentUnit.of('    '),
      EditorState.tabSize.of(4),
      EditorState.readOnly.of(!!opts.readonly),
      EditorView.editable.of(!opts.readonly),
      fontSizeCompartment.of(baseTheme(fontSize)),
      themeCompartment.of(themeExtension(theme)),
      languageCompartment.of(languageExtension(opts.language)),
      EditorView.updateListener.of((update) => {
        if (update.docChanged) opts.onChange(update.state.doc.toString())
      }),
    ],
  })

  const view = new EditorView({ state, parent: host })

  return {
    getValue: () => view.state.doc.toString(),
    setValue: (value) => {
      if (view.state.doc.toString() === value) return
      view.dispatch({
        changes: { from: 0, to: view.state.doc.length, insert: value },
      })
    },
    getCursorByteOffset: () =>
      utf8Offset(view.state.doc.toString(), view.state.selection.main.head),
    insertAtCursor: (text) => {
      const head = view.state.selection.main.head
      view.dispatch({
        changes: { from: head, insert: text },
        selection: { anchor: head + text.length },
      })
      view.focus()
    },
    setLanguage: (language) => {
      view.dispatch({
        effects: languageCompartment.reconfigure(languageExtension(language)),
      })
    },
    setFontSize: (next) => {
      const size = Math.min(Math.max(Math.round(next), 12), 24)
      if (size === fontSize) return
      fontSize = size
      view.dispatch({
        effects: fontSizeCompartment.reconfigure(baseTheme(fontSize)),
      })
    },
    setTheme: (next) => {
      if (next === theme) return
      theme = next
      view.dispatch({
        effects: themeCompartment.reconfigure(themeExtension(theme)),
      })
    },
    focus: () => view.focus(),
    destroy: () => view.destroy(),
  }
}
