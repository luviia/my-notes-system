<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { EditorState, Prec, type Extension } from '@codemirror/state'
import {
  EditorView,
  drawSelection,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
  placeholder as cmPlaceholder,
} from '@codemirror/view'
import { defaultHighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { bracketMatching, foldGutter, indentOnInput } from '@codemirror/language'
import { markdown } from '@codemirror/lang-markdown'
import { go } from '@codemirror/lang-go'
import {
  autocompletion,
  closeBrackets,
  closeBracketsKeymap,
  completionKeymap,
  type Completion,
  type CompletionContext,
  type CompletionResult,
} from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { highlightSelectionMatches, searchKeymap } from '@codemirror/search'
import { lintGutter, linter, type Diagnostic } from '@codemirror/lint'

const props = defineProps<{
  modelValue: string
  placeholder?: string
  hasWikiSuggestions?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'editor-keydown', event: KeyboardEvent): void
  (e: 'editor-keyup', event: KeyboardEvent): void
  (e: 'editor-click', event: MouseEvent): void
  (e: 'editor-scroll'): void
  (e: 'wiki-command', key: 'Escape'): void
}>()

const editorRootRef = ref<HTMLDivElement | null>(null)
let editorView: EditorView | null = null
let isApplyingExternalValue = false
let scrollCleanup: (() => void) | null = null

const goKeywordCompletions: Completion[] = [
  { label: 'func', type: 'keyword', detail: '定义函数' },
  { label: 'package', type: 'keyword', detail: '声明包名' },
  { label: 'import', type: 'keyword', detail: '导入包' },
  { label: 'var', type: 'keyword', detail: '声明变量' },
  { label: 'const', type: 'keyword', detail: '声明常量' },
  { label: 'type', type: 'keyword', detail: '声明类型' },
  { label: 'struct', type: 'keyword', detail: '结构体' },
  { label: 'interface', type: 'keyword', detail: '接口' },
  { label: 'range', type: 'keyword', detail: '遍历集合' },
  { label: 'if', type: 'keyword', detail: '条件分支' },
  { label: 'else', type: 'keyword', detail: '条件分支' },
  { label: 'for', type: 'keyword', detail: '循环' },
  { label: 'switch', type: 'keyword', detail: '分支语句' },
  { label: 'case', type: 'keyword', detail: '分支条件' },
  { label: 'return', type: 'keyword', detail: '返回结果' },
  { label: 'go', type: 'keyword', detail: '启动协程' },
  { label: 'defer', type: 'keyword', detail: '延迟执行' },
  { label: 'fmt.Println', type: 'function', detail: '输出到控制台' },
  { label: 'fmt.Printf', type: 'function', detail: '格式化输出' },
  { label: 'make', type: 'function', detail: '创建 slice/map/channel' },
  { label: 'append', type: 'function', detail: '向 slice 追加元素' },
]

function getGoFenceContext(docText: string, pos: number) {
  const lines = docText.split('\n')
  let offset = 0
  let lineIndex = 0

  for (let index = 0; index < lines.length; index += 1) {
    const lineLength = lines[index].length
    if (pos <= offset + lineLength) {
      lineIndex = index
      break
    }
    offset += lineLength + 1
  }

  let startLine = -1
  let language = ''
  for (let index = lineIndex; index >= 0; index -= 1) {
    const line = lines[index].trim()
    const match = line.match(/^```([\w+-]*)?$/)
    if (!match) {
      continue
    }
    startLine = index
    language = (match[1] ?? '').toLowerCase()
    break
  }

  if (startLine === -1 || language !== 'go') {
    return null
  }

  for (let index = startLine + 1; index <= lineIndex; index += 1) {
    if (lines[index].trim() === '```') {
      return null
    }
  }

  let codeStartOffset = 0
  for (let index = 0; index <= startLine; index += 1) {
    codeStartOffset += lines[index].length + 1
  }

  let codeEndOffset = docText.length
  for (let index = startLine + 1, currentOffset = codeStartOffset; index < lines.length; index += 1) {
    const line = lines[index]
    if (line.trim() === '```') {
      codeEndOffset = currentOffset - 1
      break
    }
    currentOffset += line.length + 1
  }

  return {
    from: codeStartOffset,
    to: Math.max(codeStartOffset, codeEndOffset),
  }
}

function goCompletionSource(context: CompletionContext): CompletionResult | null {
  const docText = context.state.doc.toString()
  const fence = getGoFenceContext(docText, context.pos)
  if (!fence) {
    return null
  }

  const word = context.matchBefore(/[\w.]+/)
  if (!word && !context.explicit) {
    return null
  }

  return {
    from: word?.from ?? context.pos,
    options: goKeywordCompletions,
    validFor: /[\w.]*/,
  }
}

function createGoDiagnostics(docText: string): Diagnostic[] {
  const diagnostics: Diagnostic[] = []
  const lines = docText.split('\n')
  let offset = 0
  let inGoFence = false
  let braceBalance = 0
  let parenBalance = 0

  for (const line of lines) {
    const trimmed = line.trim()
    const fenceMatch = trimmed.match(/^```([\w+-]*)?$/)
    if (fenceMatch) {
      const language = (fenceMatch[1] ?? '').toLowerCase()
      if (!inGoFence && language === 'go') {
        inGoFence = true
        braceBalance = 0
        parenBalance = 0
      } else if (inGoFence && language === '') {
        if (braceBalance !== 0) {
          diagnostics.push({
            from: offset,
            to: offset + line.length,
            severity: 'warning',
            message: '该 Go 代码块的大括号数量可能不匹配。',
          })
        }
        if (parenBalance !== 0) {
          diagnostics.push({
            from: offset,
            to: offset + line.length,
            severity: 'warning',
            message: '该 Go 代码块的小括号数量可能不匹配。',
          })
        }
        inGoFence = false
      }

      offset += line.length + 1
      continue
    }

    if (inGoFence) {
      const invalidForMatch = line.match(/\bfor\s+\w+(?:\s*,\s*\w+)?\s+in\s+.+\{/)
      if (invalidForMatch) {
        const matchIndex = invalidForMatch.index ?? 0
        const from = offset + matchIndex
        diagnostics.push({
          from,
          to: from + invalidForMatch[0].length,
          severity: 'error',
          message: 'Go 不支持 `for ... in ...` 语法，请改用 `for ... range ...`。',
        })
      }

      for (const char of line) {
        if (char === '{') braceBalance += 1
        if (char === '}') braceBalance -= 1
        if (char === '(') parenBalance += 1
        if (char === ')') parenBalance -= 1
      }

      if (braceBalance < 0) {
        diagnostics.push({
          from: offset,
          to: offset + line.length,
          severity: 'error',
          message: '检测到多余的 `}`。',
        })
        braceBalance = 0
      }

      if (parenBalance < 0) {
        diagnostics.push({
          from: offset,
          to: offset + line.length,
          severity: 'error',
          message: '检测到多余的 `)`。',
        })
        parenBalance = 0
      }
    }

    offset += line.length + 1
  }

  return diagnostics
}

function buildExtensions(): Extension[] {
  return [
    Prec.highest(
      keymap.of([
        {
          key: 'Escape',
          run: () => {
            if (!props.hasWikiSuggestions) {
              return false
            }
            emit('wiki-command', 'Escape')
            return true
          },
        },
      ]),
    ),
    lineNumbers(),
    foldGutter(),
    drawSelection(),
    history(),
    indentOnInput(),
    bracketMatching(),
    closeBrackets(),
    autocompletion({
      override: [goCompletionSource],
      activateOnTyping: true,
    }),
    lintGutter(),
    linter((view) => createGoDiagnostics(view.state.doc.toString())),
    highlightActiveLine(),
    highlightActiveLineGutter(),
    highlightSelectionMatches(),
    syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
    markdown({
      codeLanguages: (info) => (info.toLowerCase() === 'go' ? go().language : null),
    }),
    EditorView.lineWrapping,
    cmPlaceholder(props.placeholder ?? ''),
    keymap.of([
      indentWithTab,
      ...closeBracketsKeymap,
      ...defaultKeymap,
      ...historyKeymap,
      ...searchKeymap,
      ...completionKeymap,
    ]),
    EditorView.updateListener.of((update) => {
      if (update.docChanged && !isApplyingExternalValue) {
        emit('update:modelValue', update.state.doc.toString())
      }
    }),
    EditorView.domEventHandlers({
      keydown: (_event) => {
        emit('editor-keydown', _event)
        return _event.defaultPrevented
      },
      keyup: (_event) => {
        emit('editor-keyup', _event)
        return _event.defaultPrevented
      },
      click: (_event) => {
        emit('editor-click', _event)
        return _event.defaultPrevented
      },
    }),
    EditorView.theme({
      '&': {
        height: '100%',
        borderRadius: '16px',
        border: '1px solid #dbeafe',
        backgroundColor: '#ffffff',
      },
      '.cm-scroller': {
        overflow: 'auto',
        fontFamily: "Consolas, 'Courier New', monospace",
        lineHeight: '1.7',
      },
      '.cm-content': {
        padding: '14px 0',
        minHeight: '100%',
        caretColor: '#2563eb',
      },
      '.cm-line': {
        padding: '0 14px',
      },
      '.cm-gutters': {
        borderTopLeftRadius: '16px',
        borderBottomLeftRadius: '16px',
        borderRight: '1px solid #dbeafe',
        backgroundColor: '#f8fafc',
        color: '#94a3b8',
      },
      '.cm-activeLineGutter': {
        backgroundColor: '#eff6ff',
        color: '#2563eb',
      },
      '.cm-activeLine': {
        backgroundColor: 'rgba(37, 99, 235, 0.04)',
      },
      '&.cm-focused': {
        outline: '2px solid rgba(37, 99, 235, 0.15)',
        borderColor: '#3b82f6',
      },
      '.cm-tooltip-autocomplete': {
        border: '1px solid #bfdbfe',
        borderRadius: '12px',
        overflow: 'hidden',
      },
    }),
  ]
}

function createEditor() {
  if (!editorRootRef.value) {
    return
  }

  editorView = new EditorView({
    state: EditorState.create({
      doc: props.modelValue,
      extensions: buildExtensions(),
    }),
    parent: editorRootRef.value,
  })

  const onScroll = () => emit('editor-scroll')
  editorView.scrollDOM.addEventListener('scroll', onScroll, { passive: true })
  scrollCleanup = () => editorView?.scrollDOM.removeEventListener('scroll', onScroll)
}

watch(
  () => props.modelValue,
  (value) => {
    if (!editorView) {
      return
    }

    const currentValue = editorView.state.doc.toString()
    if (currentValue === value) {
      return
    }

    isApplyingExternalValue = true
    editorView.dispatch({
      changes: {
        from: 0,
        to: currentValue.length,
        insert: value,
      },
    })
    isApplyingExternalValue = false
  },
)

onMounted(() => {
  createEditor()
})

onBeforeUnmount(() => {
  scrollCleanup?.()
  scrollCleanup = null
  editorView?.destroy()
  editorView = null
})

function focus() {
  editorView?.focus()
}

function getSelectionHead() {
  return editorView?.state.selection.main.head ?? 0
}

function setSelection(position: number) {
  if (!editorView) {
    return
  }

  editorView.dispatch({
    selection: { anchor: position },
    scrollIntoView: true,
  })
}

function replaceRange(from: number, to: number, text: string) {
  if (!editorView) {
    return
  }

  editorView.dispatch({
    changes: { from, to, insert: text },
    selection: { anchor: from + text.length },
    scrollIntoView: true,
  })
}

function getValue() {
  return editorView?.state.doc.toString() ?? ''
}

function getScrollTop() {
  return editorView?.scrollDOM.scrollTop ?? 0
}

function getScrollHeight() {
  return editorView?.scrollDOM.scrollHeight ?? 0
}

function getClientHeight() {
  return editorView?.scrollDOM.clientHeight ?? 0
}

function setScrollTop(top: number) {
  if (!editorView) {
    return
  }
  editorView.scrollDOM.scrollTop = top
}

function getLineHeight() {
  if (!editorView) {
    return 24
  }

  const styles = window.getComputedStyle(editorView.contentDOM)
  const lineHeight = Number.parseFloat(styles.lineHeight)
  if (Number.isFinite(lineHeight)) {
    return lineHeight
  }

  const fontSize = Number.parseFloat(styles.fontSize)
  return Number.isFinite(fontSize) ? fontSize * 1.7 : 24
}

function getCursorOverlayTop() {
  if (!editorView || !editorRootRef.value) {
    return 12
  }

  const coords = editorView.coordsAtPos(editorView.state.selection.main.head)
  const rootRect = editorRootRef.value.getBoundingClientRect()
  if (!coords) {
    return 12
  }

  return Math.max(12, coords.bottom - rootRect.top + 8)
}

defineExpose({
  focus,
  getSelectionHead,
  setSelection,
  replaceRange,
  getValue,
  getScrollTop,
  getScrollHeight,
  getClientHeight,
  setScrollTop,
  getLineHeight,
  getCursorOverlayTop,
})
</script>

<template>
  <div ref="editorRootRef" class="markdown-code-editor" />
</template>

<style scoped>
.markdown-code-editor {
  width: 100%;
  height: 100%;
}
</style>
