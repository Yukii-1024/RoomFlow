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
    size?: 'sm' | 'md'
  }>(),
  { modelValue: '', disabled: false, required: false, size: 'md' },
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
    <select
      :id="id"
      class="control"
      :class="{ 'control--error': !!error, 'control--sm': size === 'sm' }"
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
    <p v-if="error" :id="`${id}-error`" class="field-msg field-msg--error">{{ error }}</p>
  </div>
</template>
