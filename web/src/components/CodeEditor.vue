<template>
  <div ref="editorRef" class="code-editor"></div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, onBeforeUnmount } from 'vue'
import { EditorView, keymap, lineNumbers, highlightSpecialChars, drawSelection, highlightActiveLine, placeholder } from '@codemirror/view'
import { EditorState } from '@codemirror/state'
import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import { syntaxHighlighting, defaultHighlightStyle, bracketMatching, indentOnInput } from '@codemirror/language'
import { javascript } from '@codemirror/lang-javascript'
import { python } from '@codemirror/lang-python'
import { json } from '@codemirror/lang-json'
import { oneDark } from '@codemirror/theme-one-dark'

const props = defineProps<{
  modelValue: string
  filename?: string
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const editorRef = ref<HTMLElement>()
let view: EditorView | null = null

function getLang(filename?: string) {
  if (!filename) return javascript()
  const ext = filename.split('.').pop()?.toLowerCase()
  switch (ext) {
    case 'py': return python()
    case 'json': return json()
    case 'sh': case 'bash': return javascript() // close enough
    case 'js': case 'ts': return javascript()
    default: return javascript()
  }
}

onMounted(() => {
  if (!editorRef.value) return

  const updateListener = EditorView.updateListener.of((update) => {
    if (update.docChanged) {
      emit('update:modelValue', update.state.doc.toString())
    }
  })

  view = new EditorView({
    state: EditorState.create({
      doc: props.modelValue || '',
      extensions: [
        lineNumbers(),
        highlightSpecialChars(),
        history(),
        drawSelection(),
        indentOnInput(),
        bracketMatching(),
        highlightActiveLine(),
        syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
        oneDark,
        keymap.of([...defaultKeymap, ...historyKeymap]),
        getLang(props.filename),
        placeholder('输入文件内容...'),
        updateListener,
        EditorView.lineWrapping,
      ],
    }),
    parent: editorRef.value,
  })
})

watch(() => props.modelValue, (newVal) => {
  if (view && newVal !== view.state.doc.toString()) {
    view.dispatch({
      changes: { from: 0, to: view.state.doc.length, insert: newVal },
    })
  }
})

onBeforeUnmount(() => {
  view?.destroy()
})
</script>

<style scoped>
.code-editor {
  min-height: 400px;
  font-size: 14px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  overflow: hidden;
}
.code-editor :deep(.cm-editor) {
  min-height: 400px;
}
.code-editor :deep(.cm-scroller) {
  font-family: 'JetBrains Mono', 'Fira Code', 'Cascadia Code', 'Consolas', 'Monaco', monospace;
}
</style>
