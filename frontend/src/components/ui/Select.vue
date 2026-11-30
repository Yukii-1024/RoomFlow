<script setup lang="ts">
import { computed, useId } from 'vue'

export interface Option {
  value: string | number
  label: string
  disabled?: boolean
}

const props = withDefaults(
  defineProps<{
    label?: string
    options: Option[]
    modelValue?: string | number
    placeholder?: string
    disabled?: boolean
    required?: boolean
    error?: string
  }>(),
  { modelValue: '', disabled: false, required: false },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const id = useId()
const describedBy = computed(() => (props.error ? `${id}-error` : undefined))

function onChange(e: Event) {
  emit('update:modelValue', (e.target as HTMLSelectElement).value)
}
</script>

<template>
  <div class="field">
    <label v-if="label" :for="id" class="field-label">
      {{ label }}
      <span v-if="required" class="field-required" aria-hidden="true">*</span>
    </label>
    <div class="select-wrap">
      <select
        :id="id"
        class="field-select"
        :class="{ 'field-select--error': !!error }"
        :value="modelValue"
        :disabled="disabled"
        :required="required"
        :aria-invalid="!!error"
        :aria-describedby="describedBy"
        @change="onChange"
      >
        <option v-if="placeholder" value="" disabled>{{ placeholder }}</option>
        <option v-for="opt in options" :key="opt.value" :value="opt.value" :disabled="opt.disabled">
          {{ opt.label }}
        </option>
      </select>
      <svg class="select-caret" width="12" height="12" viewBox="0 0 12 12" aria-hidden="true">
        <path d="M3 4.5l3 3 3-3" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
      </svg>
    </div>
    <p v-if="error" :id="`${id}-error`" class="field-msg field-msg--error">{{ error }}</p>
  </div>
</template>

<style scoped>
.field { display: flex; flex-direction: column; gap: 6px; }
.field-label { font-size: 13px; font-weight: 500; }
.field-required { color: var(--danger); margin-left: 2px; }

.select-wrap { position: relative; }
.field-select {
  width: 100%;
  height: 36px;
  padding: 0 30px 0 10px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-md);
  color: var(--text);
  appearance: none;
  transition: border-color 0.12s, box-shadow 0.12s;
}
.field-select:hover:not(:disabled) { border-color: var(--text-tertiary); }
.field-select:focus { outline: none; border-color: var(--accent); box-shadow: 0 0 0 3px var(--accent-soft); }
.field-select:disabled { background: var(--surface-muted); color: var(--text-secondary); }
.field-select--error { border-color: var(--danger); }

.select-caret {
  position: absolute;
  right: 10px;
  top: 50%;
  transform: translateY(-50%);
  pointer-events: none;
  color: var(--text-secondary);
}

.field-msg { margin: 0; font-size: 12px; color: var(--danger); }
</style>
