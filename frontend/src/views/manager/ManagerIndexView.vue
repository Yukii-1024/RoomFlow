<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Building2, Plus } from 'lucide-vue-next'
import { api } from '@/api'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Modal from '@/components/ui/Modal.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { FACILITY_LABELS, HOTEL_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'
import { useManagedHotels } from './useManagedHotels'

const router = useRouter()
const { hotels, loading, updateHotel } = useManagedHotels(() => NaN)

// ---- 新建酒店 ----
const createOpen = ref(false)
const creating = ref(false)
const form = ref({ name: '', city: '', address: '', description: '', facilities: [] as string[] })

async function submitCreate() {
  if (!form.value.name.trim() || !form.value.city.trim() || creating.value) return
  creating.value = true
  try {
    const h = await api.createHotel({
      name: form.value.name.trim(),
      city: form.value.city.trim(),
      address: form.value.address.trim(),
      description: form.value.description.trim(),
      facilities: form.value.facilities,
    })
    updateHotel(h)
    toast.success(`已创建「${h.name}」，请继续添加房型和客房后上架`)
    createOpen.value = false
    await router.push({ name: 'manager-dashboard', params: { hotelId: h.id } })
  } catch (e) {
    reportError(e, '创建失败')
  } finally {
    creating.value = false
  }
}

</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>我管理的酒店</h1>
        <p class="desc">创建酒店后，添加房型与客房，再上架对外销售。</p>
      </div>
      <Button variant="primary" @click="createOpen = true"><Plus :size="14" />新建酒店</Button>
    </div>

    <div v-if="loading"><Loading text="正在加载酒店…" /></div>
    <EmptyState v-else-if="hotels.length === 0" :icon="Building2" title="创建自己的第一家酒店" description="填写酒店信息后，添加房型与客房，再上架。你也可以继续创建多家酒店。">
      <Button variant="primary" size="sm" @click="createOpen = true">创建第一家酒店</Button>
    </EmptyState>

    <ul v-else class="hotel-list">
      <li v-for="h in hotels" :key="h.id" class="hotel-row">
        <div class="hotel-main">
          <span class="hotel-name">{{ h.name }}</span>
          <span class="hotel-meta">
            <span class="hotel-city">{{ h.city }}</span>
            <template v-if="h.address">
              <span class="meta-sep">·</span>{{ h.address }}
            </template>
          </span>
        </div>
        <Tag :tone="HOTEL_STATUS[h.status].tone" dot>{{ HOTEL_STATUS[h.status].label }}</Tag>
        <Button size="sm" :to="{ name: 'manager-dashboard', params: { hotelId: h.id } }">进入管理</Button>
      </li>
    </ul>

    <Modal :open="createOpen" title="新建酒店" width="560px" :close-on-backdrop="!creating" @close="createOpen = false">
      <form id="create-hotel-form" class="col" style="gap: 16px" @submit.prevent="submitCreate">
        <div class="form-grid">
          <Input v-model="form.name" label="酒店名称" required :maxlength="150" placeholder="请输入酒店名称" />
          <Input v-model="form.city" label="城市" required :maxlength="100" placeholder="请输入所在城市" />
          <div class="span-2">
            <Input v-model="form.address" label="地址" :maxlength="255" placeholder="街道与门牌号" />
          </div>
          <div class="span-2">
            <Textarea v-model="form.description" label="介绍" :rows="3" :maxlength="5000" placeholder="简要介绍酒店位置与特色" />
          </div>
        </div>

        <fieldset class="check-group">
          <legend>酒店设施</legend>
          <div class="check-grid">
            <label v-for="(label, value) in FACILITY_LABELS" :key="value" class="check">
              <input v-model="form.facilities" type="checkbox" :value="value" /> {{ label }}
            </label>
          </div>
        </fieldset>

        <p class="text-secondary text-sm">新酒店默认未上架，顾客暂不可见。创建后请添加房型和客房，再到酒店设置保存信息并上架。</p>
      </form>
      <template #footer>
        <Button :disabled="creating" @click="createOpen = false">取消</Button>
        <Button variant="primary" :disabled="creating || !form.name.trim() || !form.city.trim()" type="submit" form="create-hotel-form">
          {{ creating ? '创建中…' : '创建' }}
        </Button>
      </template>
    </Modal>
  </div>
</template>

<style scoped>
.hotel-list {
  margin: 0;
  padding: 0;
  list-style: none;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
}
.hotel-list > li + li { border-top: 1px solid var(--border); }
.hotel-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  align-items: center;
  gap: 24px;
  padding: 14px 18px;
  transition: background-color 0.12s;
}
.hotel-row:hover { background: var(--surface-hover); }
.hotel-main { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.hotel-name { font-size: 14px; font-weight: 600; }
.hotel-meta {
  font-size: 12px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.hotel-city { color: var(--text); }
.meta-sep { margin: 0 6px; color: var(--text-tertiary); }

.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px 16px; }
.span-2 { grid-column: span 2; }

.check-group {
  margin: 0;
  padding: 10px 14px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}
.check-group legend { padding: 0 4px; font-size: 12px; color: var(--text-secondary); }
.check-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 8px 16px;
}
.check { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; }
.check input { margin: 0; accent-color: var(--accent); }

@media (max-width: 640px) {
  .hotel-row { grid-template-columns: minmax(0, 1fr) auto; gap: 12px; }
  .hotel-row > .btn { grid-column: 1 / -1; justify-self: start; }
  .form-grid { grid-template-columns: 1fr; }
  .span-2 { grid-column: auto; }
}
</style>
