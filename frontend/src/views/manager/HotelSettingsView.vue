<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type HotelStatus } from '@/api'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import { HOTEL_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels } = useManagedHotels(hotelId)

const form = ref({ name: '', city: '', address: '', description: '' })
const saving = ref(false)
const statusBusy = ref(false)
const loaded = ref(false)

async function reload() {
  await loadHotels()
  if (hotel.value) {
    const h = hotel.value
    form.value = { name: h.name, city: h.city, address: h.address, description: h.description }
    loaded.value = true
  }
}

async function save() {
  if (!form.value.name.trim() || !form.value.city.trim() || saving.value) return
  saving.value = true
  try {
    await api.updateHotel(hotelId(), {
      name: form.value.name.trim(),
      city: form.value.city.trim(),
      address: form.value.address.trim(),
      description: form.value.description.trim(),
    })
    toast.success('酒店信息已保存')
    await reload()
  } catch (e) {
    reportError(e, '保存失败')
  } finally {
    saving.value = false
  }
}

async function toggleStatus() {
  if (!hotel.value || statusBusy.value) return
  const next: HotelStatus = hotel.value.status === 'active' ? 'inactive' : 'active'
  if (next === 'active') {
    const ready = await preflight()
    if (!ready) return
  }
  statusBusy.value = true
  try {
    await api.setHotelStatus(hotelId(), next)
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
    const [types, rooms] = await Promise.all([api.listRoomTypes(hotelId()), api.listRooms(hotelId())])
    const activeRooms = rooms.items.filter((r) => r.status === 'active').length
    if (types.items.length === 0) {
      toast.error('还没有启用中的房型，请先在「房型」页新增')
      return false
    }
    if (activeRooms === 0) {
      toast.error('还没有可运营的客房，请先在「客房」页添加')
      return false
    }
  } catch {
    // 检查失败不阻塞，交给后端校验
  }
  return true
}

const isActive = computed(() => hotel.value?.status === 'active')
const dirty = computed(() => {
  const h = hotel.value
  if (!h) return false
  return form.value.name !== h.name || form.value.city !== h.city || form.value.address !== h.address || form.value.description !== h.description
})

onMounted(reload)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="row" style="gap: 12px">
          <h1>酒店设置</h1>
          <Tag v-if="hotel" :tone="HOTEL_STATUS[hotel.status].tone">{{ HOTEL_STATUS[hotel.status].label }}</Tag>
        </div>
        <p class="desc">基本信息与上下架。设施标签暂不支持修改。</p>
      </div>
      <Button v-if="hotel" :variant="isActive ? 'secondary' : 'primary'" :disabled="statusBusy" @click="toggleStatus">
        {{ statusBusy ? '处理中…' : isActive ? '下架酒店' : '上架酒店' }}
      </Button>
    </div>

    <div v-if="!loaded"><Loading /></div>
    <template v-else>
      <form class="col" style="gap: 14px; max-width: 640px" @submit.prevent="save">
        <div class="two-col">
          <Input v-model="form.name" label="酒店名称" required :maxlength="150" />
          <Input v-model="form.city" label="城市" required :maxlength="100" />
        </div>
        <Input v-model="form.address" label="地址" :maxlength="255" />
        <Textarea v-model="form.description" label="介绍" :rows="6" :maxlength="5000" />
        <div class="row" style="gap: 8px">
          <Button type="submit" variant="primary" :disabled="saving || !dirty || !form.name.trim() || !form.city.trim()">{{ saving ? '保存中…' : '保存修改' }}</Button>
          <Button v-if="dirty" variant="ghost" @click="reload">放弃修改</Button>
        </div>
      </form>

      <section class="panel">
        <h3>上架状态</h3>
        <p class="text-secondary text-sm" style="margin-top: 4px">
          {{ isActive ? '酒店对顾客可见，可以接受新预订。' : '酒店对顾客不可见；已有订单不受影响，仍可办理入住和退房。' }}
        </p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 14px 16px; }
.panel { margin-top: 32px; padding: 16px; border: 1px solid var(--border); border-radius: var(--radius-lg); background: var(--surface); max-width: 640px; }
</style>
