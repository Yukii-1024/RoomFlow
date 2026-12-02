<script setup lang="ts">
import { computed, useAttrs, useId } from 'vue'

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

// inputmode 等原生属性透传给 <input>，而不是外层容器
defineOptions({ inheritAttrs: false })
const attrs = useAttrs()
const inputAttrs = computed(() => {
  const { class: _c, style: _s, ...rest } = attrs
  return rest
})

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

const id = useId()
const describedBy = computed(() => (props.error ? `${id}-error` : props.hint ? `${id}-hint` : undefined))

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLInputElement).value)
}
</script>

<template>
  <div class="field" :class="attrs.class" :style="(attrs.style as any)">
    <label v-if="label" :for="id" class="field-label">
      {{ label }}
      <span v-if="required" class="field-required" aria-hidden="true">*</span>
    </label>
    <input
      :id="id"
      :type="type"
      class="control"
      :class="{ 'control--error': !!error }"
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
      v-bind="inputAttrs"
      @input="onInput"
    />
    <p v-if="error" :id="`${id}-error`" class="field-msg field-msg--error">{{ error }}</p>
    <p v-else-if="hint" :id="`${id}-hint`" class="field-msg">{{ hint }}</p>
  </div>
</template>
