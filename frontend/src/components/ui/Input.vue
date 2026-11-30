<script setup lang="ts">
import { computed, useId } from 'vue'

const props = withDefaults(
  defineProps<{
    label?: string
    type?: string
    modelValue?: string | number
    placeholder?: string
    disabled?: boolean
    required?: boolean
    error?: string
    hint?: string
    min?: string | number
    max?: string | number
    step?: string | number
    maxlength?: number
    autocomplete?: string
  }>(),
  { type: 'text', modelValue: '', disabled: false, required: false },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const id = useId()
const describedBy = computed(() => (props.error ? `${id}-error` : props.hint ? `${id}-hint` : undefined))

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLInputElement).value)
}
</script>

<template>
  <div class="field">
    <label v-if="label" :for="id" class="field-label">
      {{ label }}
      <span v-if="required" class="field-required" aria-hidden="true">*</span>
    </label>
    <input
      :id="id"
      :type="type"
      class="field-input"
      :class="{ 'field-input--error': !!error }"
      :value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :required="required"
      :min="min"
      :max="max"
      :step="step"
      :maxlength="maxlength"
      :autocomplete="autocomplete"
      :aria-invalid="!!error"
      :aria-describedby="describedBy"
      @input="onInput"
    />
    <p v-if="error" :id="`${id}-error`" class="field-msg field-msg--error">{{ error }}</p>
    <p v-else-if="hint" :id="`${id}-hint`" class="field-msg">{{ hint }}</p>
  </div>
</template>

<style scoped>
.field { display: flex; flex-direction: column; gap: 6px; }
.field-label { font-size: 13px; font-weight: 500; color: var(--text); }
.field-required { color: var(--danger); margin-left: 2px; }

.field-input {
  width: 100%;
  height: 36px;
  padding: 0 10px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  color: var(--text);
  transition: border-color 0.12s, box-shadow 0.12s;
}
.field-input::placeholder { color: var(--text-tertiary); }
.field-input:hover:not(:disabled) { border-color: var(--text-tertiary); }
.field-input:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
.field-input:disabled { background: var(--surface-muted); color: var(--text-secondary); cursor: not-allowed; }
.field-input--error { border-color: var(--danger); }
.field-input--error:focus { box-shadow: 0 0 0 3px var(--danger-soft); }

.field-msg { margin: 0; font-size: 12px; color: var(--text-secondary); }
.field-msg--error { color: var(--danger); }
</style>
