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
      class="control"
      :class="{ 'control--error': !!error }"
      :rows="rows"
      :placeholder="placeholder"
      :maxlength="maxlength"
      :aria-invalid="!!error"
    />
    <p v-if="error" class="field-msg field-msg--error">{{ error }}</p>
  </div>
</template>
