<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Plus, Wrench } from 'lucide-vue-next'
import { api, type Room, type RoomStatus, type RoomType } from '@/api'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Select from '@/components/ui/Select.vue'
import Modal from '@/components/ui/Modal.vue'
import Table from '@/components/ui/Table.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { ROOM_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels } = useManagedHotels(hotelId)

const rooms = ref<Room[]>([])
const roomTypes = ref<RoomType[]>([])
const loading = ref(true)

const typeFilter = ref<string>('')
const typeOptions = computed(() => [
  { value: '', label: '全部房型' },
  ...roomTypes.value.map((t) => ({ value: String(t.id), label: `${t.name}${t.status === 'inactive' ? '（已停用）' : ''}` })),
])
const filtered = computed(() =>
  typeFilter.value ? rooms.value.filter((r) => String(r.room_type_id) === typeFilter.value) : rooms.value,
)

const counts = computed(() => {
  const c = { active: 0, maintenance: 0, inactive: 0 }
  for (const r of rooms.value) c[r.status]++
  return c
})

// ---- 批量状态 ----
const selected = ref<number[]>([])
const batchBusy = ref(false)

const allSelected = computed(() => filtered.value.length > 0 && filtered.value.every((r) => selected.value.includes(r.id)))

function toggleAll() {
  if (allSelected.value) {
    selected.value = selected.value.filter((id) => !filtered.value.some((r) => r.id === id))
  } else {
    selected.value = [...new Set([...selected.value, ...filtered.value.map((r) => r.id)])]
  }
}

function toggleOne(id: number) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter((x) => x !== id)
    : [...selected.value, id]
}

async function batchStatus(status: RoomStatus) {
  if (selected.value.length === 0 || batchBusy.value) return
  batchBusy.value = true
  try {
    await Promise.all(selected.value.map((id) => api.setRoomStatus(id, status, '')))
    toast.success(`已更新 ${selected.value.length} 间客房`)
    selected.value = []
    await load()
  } catch (e) {
    reportError(e, '批量更新失败')
    await load()
  } finally {
    batchBusy.value = false
  }
}

watch(typeFilter, () => { selected.value = [] })

async function load() {
  loading.value = true
  try {
    const [r, t] = await Promise.all([api.listRooms(hotelId()), api.listManagedRoomTypes(hotelId())])
    rooms.value = r.items
    roomTypes.value = t.items
  } catch (e) {
    reportError(e, '加载客房失败')
  } finally {
    loading.value = false
  }
}

// ---- 新建 / 编辑 ----
const editOpen = ref(false)
const editing = ref<Room | null>(null)
const saving = ref(false)
const form = ref({ room_no: '', room_type_id: '' })

function openCreate() {
  editing.value = null
  form.value = { room_no: '', room_type_id: roomTypes.value[0] ? String(roomTypes.value[0].id) : '' }
  editOpen.value = true
}

function openEdit(r: Room) {
  editing.value = r
  form.value = { room_no: r.room_no, room_type_id: String(r.room_type_id) }
  editOpen.value = true
}

async function save() {
  if (!form.value.room_no.trim() || !form.value.room_type_id || saving.value) return
  saving.value = true
  try {
    const body = { room_no: form.value.room_no.trim(), room_type_id: Number(form.value.room_type_id) }
    if (editing.value) {
      await api.updateRoom(editing.value.id, body)
      toast.success('客房已更新')
    } else {
      await api.createRoom(hotelId(), { ...body, features: [] })
      toast.success('客房已添加')
    }
    editOpen.value = false
    await load()
  } catch (e) {
    reportError(e, '保存失败')
  } finally {
    saving.value = false
  }
}

// ---- 状态 ----
const statusOpen = ref(false)
const statusTarget = ref<Room | null>(null)
const statusValue = ref<RoomStatus>('maintenance')
const statusReason = ref('')
const statusBusy = ref(false)

const STATUS_OPTIONS = (['active', 'maintenance', 'inactive'] as RoomStatus[]).map((s) => ({ value: s, label: ROOM_STATUS[s].label }))

function openStatus(r: Room) {
  statusTarget.value = r
  statusValue.value = r.status === 'active' ? 'maintenance' : 'active'
  statusReason.value = r.status_reason
  statusOpen.value = true
}

async function submitStatus() {
  if (!statusTarget.value || statusBusy.value) return
  statusBusy.value = true
  try {
    await api.setRoomStatus(statusTarget.value.id, statusValue.value, statusValue.value === 'active' ? '' : statusReason.value.trim())
    toast.success('状态已更新')
    statusOpen.value = false
    await load()
  } catch (e) {
    reportError(e, '更新状态失败')
  } finally {
    statusBusy.value = false
  }
}

// ---- 删除 ----
const deleteTarget = ref<Room | null>(null)
const deleting = ref(false)

async function confirmDelete() {
  if (!deleteTarget.value || deleting.value) return
  deleting.value = true
  try {
    await api.deleteRoom(deleteTarget.value.id)
    toast.success('客房已删除')
    deleteTarget.value = null
    await load()
  } catch (e) {
    reportError(e, '删除失败')
  } finally {
    deleting.value = false
  }
}

onMounted(async () => {
  await loadHotels()
  load()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>客房</h1>
        <p class="desc">
          {{ hotel?.name }} · 共 {{ rooms.length }} 间
          <span class="count-sep">·</span>可运营 <span class="num">{{ counts.active }}</span>
          <span class="count-sep">·</span>维修 <span class="num">{{ counts.maintenance }}</span>
          <span class="count-sep">·</span>停用 <span class="num">{{ counts.inactive }}</span>
        </p>
      </div>
      <Button variant="primary" :disabled="loading || roomTypes.length === 0" @click="openCreate"><Plus :size="14" />添加客房</Button>
    </div>

    <p class="hint text-secondary text-sm">
      只有启用房型下的可运营客房可接受预订。准备完成后，
      <RouterLink :to="{ name: 'manager-hotel', params: { hotelId: props.hotelId } }">前往酒店设置保存信息并上架</RouterLink>。
    </p>

    <div class="toolbar">
      <div class="row wrap">
        <Select v-model="typeFilter" :options="typeOptions" style="width: 180px" />
        <template v-if="selected.length">
          <span class="text-sm text-secondary">已选 <span class="num">{{ selected.length }}</span> 间</span>
          <Button size="sm" :disabled="batchBusy" @click="batchStatus('maintenance')">设为维修</Button>
          <Button size="sm" :disabled="batchBusy" @click="batchStatus('active')">设为可运营</Button>
          <button type="button" class="link-btn" @click="selected = []">清除</button>
        </template>
      </div>
      <span class="text-sm text-tertiary num">显示 {{ filtered.length }} 间</span>
    </div>

    <div v-if="loading"><Loading text="正在加载客房…" /></div>
    <EmptyState v-else-if="roomTypes.length === 0" title="请先创建房型" description="客房必须归属于一个房型。">
      <Button variant="primary" size="sm" :to="{ name: 'manager-room-types', params: { hotelId: props.hotelId } }">去创建房型</Button>
    </EmptyState>
    <EmptyState v-else-if="filtered.length === 0" title="没有客房" description="添加客房后才能接受预订。">
      <Button variant="primary" size="sm" @click="openCreate">添加客房</Button>
    </EmptyState>

    <div v-else class="table-wrap">
      <Table>
        <template #head>
          <tr>
            <th class="select-col">
              <input
                type="checkbox"
                class="check"
                :checked="allSelected"
                :indeterminate="selected.length > 0 && !allSelected"
                aria-label="全选当前列表"
                @change="toggleAll"
              />
            </th>
            <th>房号</th>
            <th>房型</th>
            <th>运营状态</th>
            <th>原因</th>
            <th class="text-right">操作</th>
          </tr>
        </template>
        <tr v-for="r in filtered" :key="r.id">
          <td class="select-col">
            <input
              type="checkbox"
              class="check"
              :checked="selected.includes(r.id)"
              :aria-label="`选择 ${r.room_no}`"
              @change="toggleOne(r.id)"
            />
          </td>
          <td><span class="cell-main num">{{ r.room_no }}</span></td>
          <td>{{ r.room_type_name }}</td>
          <td><Tag :tone="ROOM_STATUS[r.status].tone" dot>{{ ROOM_STATUS[r.status].label }}</Tag></td>
          <td class="text-secondary">{{ r.status_reason || '—' }}</td>
          <td class="text-right">
            <div class="row actions">
              <Button size="sm" @click="openStatus(r)"><Wrench :size="13" />{{ r.status === 'active' ? '设为维修' : '恢复' }}</Button>
              <Button size="sm" variant="ghost" @click="openEdit(r)">编辑</Button>
              <Button size="sm" variant="ghost" @click="deleteTarget = r">删除</Button>
            </div>
          </td>
        </tr>
      </Table>
    </div>

    <!-- 新建 / 编辑 -->
    <Modal :open="editOpen" :title="editing ? '编辑客房' : '添加客房'" width="420px" :close-on-backdrop="!saving" @close="editOpen = false">
      <div class="col" style="gap: 14px">
        <Input v-model="form.room_no" label="房号" required :maxlength="32" placeholder="例如：801" />
        <Select v-model="form.room_type_id" label="所属房型" required :options="typeOptions.slice(1)" />
      </div>
      <template #footer>
        <Button :disabled="saving" @click="editOpen = false">取消</Button>
        <Button variant="primary" :disabled="saving || !form.room_no.trim() || !form.room_type_id" @click="save">{{ saving ? '保存中…' : '保存' }}</Button>
      </template>
    </Modal>

    <!-- 状态 -->
    <Modal :open="statusOpen" title="设置运营状态" width="420px" :close-on-backdrop="!statusBusy" @close="statusOpen = false">
      <div class="col" style="gap: 14px">
        <p class="text-sm">客房 <strong class="num">{{ statusTarget?.room_no }}</strong></p>
        <Select v-model="statusValue" label="状态" :options="STATUS_OPTIONS" />
        <Input v-if="statusValue !== 'active'" v-model="statusReason" label="原因" :maxlength="255" placeholder="例如：空调故障" />
        <p class="text-xs text-tertiary">维修 / 停用的客房不计入可售库存，但不会影响已有订单。</p>
      </div>
      <template #footer>
        <Button :disabled="statusBusy" @click="statusOpen = false">取消</Button>
        <Button variant="primary" :disabled="statusBusy" @click="submitStatus">{{ statusBusy ? '保存中…' : '保存' }}</Button>
      </template>
    </Modal>

    <!-- 删除 -->
    <Modal :open="!!deleteTarget" title="删除客房" width="400px" @close="deleteTarget = null">
      <p>确认删除客房 <strong class="num">{{ deleteTarget?.room_no }}</strong>？</p>
      <p class="text-secondary text-sm" style="margin-top: 8px">仅当该客房没有关联的有效订单时才能删除；正在入住的客房无法删除。</p>
      <template #footer>
        <Button :disabled="deleting" @click="deleteTarget = null">取消</Button>
        <Button variant="danger" :disabled="deleting" @click="confirmDelete">{{ deleting ? '删除中…' : '确认删除' }}</Button>
      </template>
    </Modal>
  </div>
</template>

<style scoped>
.hint { margin-bottom: 16px; }
.count-sep { margin: 0 6px; color: var(--text-tertiary); }
.toolbar { margin-bottom: 12px; }
.actions { justify-content: flex-end; gap: 6px; }
.select-col { width: 40px; }
.check { width: 14px; height: 14px; margin: 0; accent-color: var(--accent); }
.link-btn { border: 0; padding: 0 4px; background: none; font-size: 13px; color: var(--accent-text); }
.link-btn:hover { text-decoration: underline; text-underline-offset: 3px; }
</style>
