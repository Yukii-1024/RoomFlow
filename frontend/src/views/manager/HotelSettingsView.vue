<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { api, type HotelStatus } from '@/api'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import { FACILITY_LABELS, HOTEL_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels, updateHotel } = useManagedHotels(hotelId)

const form = ref({ name: '', city: '', address: '', description: '', facilities: [] as string[] })
const saving = ref(false)
const statusBusy = ref(false)
const loaded = ref(false)

async function reload() {
  await loadHotels()
  if (hotel.value) {
    const h = hotel.value
    form.value = { name: h.name, city: h.city, address: h.address, description: h.description, facilities: [...h.facilities] }
    loaded.value = true
  }
}

async function save() {
  if (!form.value.name.trim() || !form.value.city.trim() || saving.value) return
  saving.value = true
  try {
    const updated = await api.updateHotel(hotelId(), {
      name: form.value.name.trim(),
      city: form.value.city.trim(),
      address: form.value.address.trim(),
      description: form.value.description.trim(),
      facilities: form.value.facilities,
    })
    updateHotel(updated)
    toast.success('酒店信息已保存')
    await reload()
  } catch (e) {
    reportError(e, '保存失败')
  } finally {
    saving.value = false
  }
}

async function toggleStatus() {
  if (!hotel.value || statusBusy.value || saving.value) return
  if (dirty.value) {
    toast.error('请先保存酒店信息，再调整上架状态')
    return
  }
  const next: HotelStatus = hotel.value.status === 'active' ? 'inactive' : 'active'
  statusBusy.value = true
  try {
    if (next === 'active' && !(await preflight())) return
    updateHotel(await api.setHotelStatus(hotelId(), next))
    toast.success(next === 'active' ? '酒店已上架' : '酒店已下架')
    await reload()
  } catch (e) {
    reportError(e, '操作失败')
  } finally {
    statusBusy.value = false
  }
}

/** 上架前检查：至少 1 个启用房型、至少 1 间可运营客房，否则顾客端看不到任何东西。 */
async function preflight(): Promise<boolean> {
  try {
    const [types, rooms] = await Promise.all([api.listManagedRoomTypes(hotelId()), api.listRooms(hotelId())])
    const activeTypeIds = new Set(types.items.filter((t) => t.status === 'active').map((t) => t.id))
    const activeRooms = rooms.items.some((r) => r.status === 'active' && activeTypeIds.has(r.room_type_id))
    if (activeTypeIds.size === 0) {
      toast.error('还没有启用中的房型，请先在「房型」页新增')
      return false
    }
    if (!activeRooms) {
      toast.error('请先为启用中的房型添加至少一间可运营客房')
      return false
    }
  } catch (e) {
    reportError(e, '上架检查失败，请重试')
    return false
  }
  return true
}

const isActive = computed(() => hotel.value?.status === 'active')
const dirty = computed(() => {
  const h = hotel.value
  if (!h) return false
  return form.value.name !== h.name || form.value.city !== h.city || form.value.address !== h.address || form.value.description !== h.description ||
    form.value.facilities.length !== h.facilities.length || form.value.facilities.some((facility) => !h.facilities.includes(facility))
})

onBeforeRouteLeave(() => {
  if (!dirty.value || saving.value) return true
  return window.confirm('酒店信息有未保存的修改，确定离开吗？')
})

onMounted(reload)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="row" style="gap: 10px">
          <h1>酒店设置</h1>
          <Tag v-if="hotel" :tone="HOTEL_STATUS[hotel.status].tone" dot>{{ HOTEL_STATUS[hotel.status].label }}</Tag>
        </div>
        <p class="desc">维护酒店基本信息与设施；保存后可调整上下架状态。</p>
      </div>
      <Button v-if="hotel" :variant="isActive ? 'secondary' : 'primary'" :disabled="statusBusy || saving || dirty" @click="toggleStatus">
        {{ statusBusy ? '处理中…' : isActive ? '下架酒店' : '上架酒店' }}
      </Button>
    </div>

    <div v-if="!loaded"><Loading text="正在加载酒店信息…" /></div>
    <template v-else>
      <form class="settings-form" @submit.prevent="save">
        <section class="block">
          <h3 class="block-title">基本信息</h3>
          <div class="form-grid">
            <Input v-model="form.name" label="酒店名称" required :maxlength="150" />
            <Input v-model="form.city" label="城市" required :maxlength="100" />
            <div class="span-2">
              <Input v-model="form.address" label="地址" :maxlength="255" />
            </div>
            <div class="span-2">
              <Textarea v-model="form.description" label="介绍" :rows="5" :maxlength="5000" />
            </div>
          </div>
        </section>

        <section class="block">
          <h3 class="block-title">酒店设施</h3>
          <div class="check-group">
            <div class="check-grid">
              <label v-for="(label, value) in FACILITY_LABELS" :key="value" class="check">
                <input v-model="form.facilities" type="checkbox" :value="value" /> {{ label }}
              </label>
            </div>
          </div>
        </section>

        <section class="block">
          <h3 class="block-title">上架状态</h3>
          <p class="text-secondary text-sm">{{ isActive ? '酒店对顾客可见，可以接受新预订。' : '酒店对顾客不可见；已有订单不受影响，仍可办理入住和退房。' }}</p>
          <p v-if="!isActive" class="text-sm status-links">
            上架前请先 <RouterLink :to="{ name: 'manager-room-types', params: { hotelId: props.hotelId } }">添加并启用房型</RouterLink>，
            再 <RouterLink :to="{ name: 'manager-rooms', params: { hotelId: props.hotelId } }">添加可运营客房</RouterLink>。
          </p>
        </section>

        <div class="form-actions">
          <Button type="submit" variant="primary" :disabled="saving || !dirty || !form.name.trim() || !form.city.trim()">{{ saving ? '保存中…' : '保存修改' }}</Button>
          <Button v-if="dirty" variant="ghost" @click="reload">放弃修改</Button>
          <span v-if="dirty" class="text-secondary text-sm">有未保存的修改，请先保存，再上架或下架。</span>
        </div>
      </form>
    </template>
  </div>
</template>

<style scoped>
.settings-form { max-width: 760px; }

.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px 16px; }
.span-2 { grid-column: span 2; }

.check-group {
  margin: 0;
  padding: 10px 14px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}
.check-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(130px, 1fr)); gap: 8px 16px; }
.check { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; }
.check input { margin: 0; accent-color: var(--accent); }

.status-links { margin-top: 8px; }

.form-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding-top: 20px;
  border-top: 1px solid var(--border);
}
.form-actions .text-sm { color: var(--text-secondary); }

@media (max-width: 640px) {
  .form-grid { grid-template-columns: 1fr; }
  .span-2 { grid-column: auto; }
}
</style>
