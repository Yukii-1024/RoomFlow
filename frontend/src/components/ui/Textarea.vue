<script setup lang="ts">
import { useId } from 'vue'

withDefaults(
  defineProps<{
    label?: string
    rows?: number
    placeholder?: string
    maxlength?: number
    error?: string
  }>(),
  { rows: 3 },
)

const model = defineModel<string>({ default: '' })
const id = useId()
</script>

<template>
  <div class="field">
    <label v-if="label" :for="id" class="field-label">{{ label }}</label>
    <textarea
      :id="id"
      v-model="model"
      class="field-textarea"
      :class="{ 'field-textarea--error': !!error }"
      :rows="rows"
      :placeholder="placeholder"
      :maxlength="maxlength"
      :aria-invalid="!!error"
    />
    <p v-if="error" class="field-msg field-msg--error">{{ error }}</p>
  </div>
</template>

<style scoped>
.field { display: flex; flex-direction: column; gap: 6px; }
.field-label { font-size: 13px; font-weight: 500; }

.field-textarea {
  width: 100%;
  padding: 8px 10px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  color: var(--text);
  resize: vertical;
  line-height: 1.5;
  transition: border-color 0.12s, box-shadow 0.12s;
}
.field-textarea::placeholder { color: var(--text-tertiary); }
.field-textarea:hover:not(:disabled) { border-color: var(--text-tertiary); }
.field-textarea:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
.field-textarea--error { border-color: var(--danger); }

.field-msg { margin: 0; font-size: 12px; color: var(--danger); }
</style>
