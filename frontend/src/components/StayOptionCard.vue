<script setup lang="ts">
import type { StayOption } from '@/api'
import { formatMoney } from '@/utils/format'
import { AMENITY_LABELS, FEATURE_LABELS, labelList } from '@/utils/status'
import Button from './ui/Button.vue'

defineProps<{ option: StayOption; disabled?: boolean }>()
defineEmits<{ choose: [option: StayOption] }>()
</script>

<template>
  <article class="opt">
    <div class="opt-head">
      <div class="grow">
        <h3>{{ option.hotel_name }}</h3>
        <p class="opt-sub">{{ option.room_type_name }} · {{ option.city }}<template v-if="option.address"> · {{ option.address }}</template></p>
      </div>
      <div class="opt-price">
        <strong class="num">{{ formatMoney(option.quote.total) }}</strong>
        <span>{{ option.quote.nights }} 晚合计</span>
      </div>
    </div>
    <p class="opt-meta num">
      {{ option.check_in }} → {{ option.check_out }} · {{ option.guests }} 位 · 可订 {{ option.available_count }} 间 · 最多 {{ option.max_guests }} 位
    </p>
    <p v-if="option.features.length || option.amenities.length" class="opt-meta">
      {{ [...labelList(option.features, FEATURE_LABELS), ...labelList(option.amenities, AMENITY_LABELS)].join(' · ') }}
    </p>
    <ul v-if="option.match_notes.length" class="opt-notes">
      <li v-for="note in option.match_notes" :key="note">{{ note }}</li>
    </ul>
    <div class="opt-foot">
      <Button size="sm" :disabled="disabled" @click="$emit('choose', option)">选择并核对</Button>
    </div>
  </article>
</template>

<style scoped>
.opt {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface);
}
.opt-head { display: flex; align-items: flex-start; gap: 12px; }
.opt h3 { font-size: 14px; }
.opt-sub { font-size: 12px; color: var(--text-secondary); }
.opt-price { display: flex; flex-direction: column; align-items: flex-end; flex-shrink: 0; }
.opt-price strong { font-size: 15px; }
.opt-price span { font-size: 11px; color: var(--text-tertiary); }
.opt-meta { font-size: 12px; color: var(--text-secondary); }
.opt-notes { margin: 2px 0 0; padding-left: 16px; font-size: 12px; color: var(--text-secondary); }
.opt-foot { display: flex; justify-content: flex-end; margin-top: 4px; }
</style>
