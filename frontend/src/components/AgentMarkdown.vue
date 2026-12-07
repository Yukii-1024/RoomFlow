<script lang="ts">
import DOMPurify from 'dompurify'

DOMPurify.addHook('afterSanitizeAttributes', (node) => {
  if (node.tagName === 'A' && node.getAttribute('href')) {
    node.setAttribute('target', '_blank')
    node.setAttribute('rel', 'noopener noreferrer')
  }
})
</script>

<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'

const props = defineProps<{ content: string }>()

const html = computed(() => DOMPurify.sanitize(
  marked.parse(props.content, { async: false, gfm: true, breaks: true }),
))
</script>

<template>
  <div class="markdown" v-html="html" />
</template>

<style scoped>
.markdown {
  font-size: 14px;
  line-height: 1.65;
  overflow-wrap: anywhere;
}
.markdown :deep(> :first-child) { margin-top: 0; }
.markdown :deep(> :last-child) { margin-bottom: 0; }
.markdown :deep(p) { margin: 0 0 8px; }
.markdown :deep(ul),
.markdown :deep(ol) { margin: 0 0 8px; padding-left: 20px; }
.markdown :deep(li) { margin: 2px 0; }
.markdown :deep(li > p) { margin: 0; }
.markdown :deep(strong) { font-weight: 600; }
.markdown :deep(em) { font-style: italic; }
.markdown :deep(a) { color: var(--accent-text); text-decoration: underline; text-underline-offset: 3px; }
.markdown :deep(code) {
  padding: 1px 4px;
  border-radius: 4px;
  background: var(--surface-muted);
  font-family: var(--font-mono, ui-monospace, monospace);
  font-size: 0.9em;
}
.markdown :deep(pre) {
  margin: 0 0 8px;
  padding: 10px 12px;
  overflow-x: auto;
  border-radius: var(--radius-md);
  background: var(--surface-muted);
}
.markdown :deep(pre code) { padding: 0; background: none; }
.markdown :deep(h1),
.markdown :deep(h2),
.markdown :deep(h3),
.markdown :deep(h4) { margin: 12px 0 6px; font-size: 14px; font-weight: 600; }
.markdown :deep(blockquote) {
  margin: 0 0 8px;
  padding-left: 10px;
  border-left: 2px solid var(--border-strong);
  color: var(--text-secondary);
}
.markdown :deep(hr) { margin: 12px 0; border: 0; border-top: 1px solid var(--border); }
.markdown :deep(table) { width: 100%; margin: 0 0 8px; border-collapse: collapse; font-size: 13px; }
.markdown :deep(th),
.markdown :deep(td) { padding: 4px 8px; border: 1px solid var(--border); text-align: left; }
.markdown :deep(th) { background: var(--surface-muted); font-weight: 600; }
</style>
