<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Plus } from 'lucide-vue-next'
import { api, type RoomType } from '@/api'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Modal from '@/components/ui/Modal.vue'
import Table from '@/components/ui/Table.vue'
import Tag from '@/components/ui/Tag.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { formatMoney } from '@/utils/format'
import { AMENITY_LABELS, FEATURE_LABELS, ROOM_TYPE_STATUS, labelList } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'
import { useManagedHotels } from './useManagedHotels'

const props = defineProps<{ hotelId: string }>()
const hotelId = () => Number(props.hotelId)
const { hotel, loadHotels } = useManagedHotels(hotelId)

const types = ref<RoomType[]>([])
const loading = ref(true)

const AMENITIES = Object.keys(AMENITY_LABELS)
const FEATURES = Object.keys(FEATURE_LABELS)
async function load() {
  loading.value = true
  try {
    types.value = (await api.listManagedRoomTypes(hotelId())).items
  } catch (e) {
    reportError(e, '加载房型失败')
  } finally {
    loading.value = false
  }
}

// ---- 新建 / 编辑 ----
const editOpen = ref(false)
const editing = ref<RoomType | null>(null)
const saving = ref(false)

interface Form {
  name: string
  description: string
  base_price: string
  max_guests: string
  area: string
  amenities: string[]
  features: string[]
}
const blank = (): Form => ({ name: '', description: '', base_price: '', max_guests: '2', area: '', amenities: [], features: [] })
const form = ref<Form>(blank())
const errors = ref<{ base_price?: string; max_guests?: string; area?: string }>({})

const isEdit = computed(() => editing.value !== null)
const activeCount = computed(() => types.value.filter((t) => t.status === 'active').length)

// ---- 批量状态 ----
const selected = ref<number[]>([])
const batchBusy = ref(false)

const allSelected = computed(() => types.value.length > 0 && types.value.every((t) => selected.value.includes(t.id)))

function toggleAll() {
  if (allSelected.value) selected.value = []
  else selected.value = types.value.map((t) => t.id)
}

function toggleOne(id: number) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter((x) => x !== id)
    : [...selected.value, id]
}

async function batchStatus(status: 'active' | 'inactive') {
  if (selected.value.length === 0 || batchBusy.value) return
  batchBusy.value = true
  try {
    await Promise.all(selected.value.map((id) => api.setRoomTypeStatus(id, status)))
    toast.success(`已更新 ${selected.value.length} 个房型`)
    selected.value = []
    await load()
  } catch (e) {
    reportError(e, '批量更新失败')
    await load()
  } finally {
    batchBusy.value = false
  }
}

function toggle(list: string[], key: string) {
  const i = list.indexOf(key)
  if (i === -1) list.push(key)
  else list.splice(i, 1)
}

function openCreate() {
  editing.value = null
  form.value = blank()
  errors.value = {}
  editOpen.value = true
}

function openEdit(t: RoomType) {
  editing.value = t
  form.value = {
    name: t.name,
    description: t.description,
    base_price: t.base_price,
    max_guests: String(t.max_guests),
    area: t.area === null ? '' : String(t.area),
    amenities: [...t.amenities],
    features: [...t.features],
  }
  errors.value = {}
  editOpen.value = true
}

function validate(): boolean {
  errors.value = {}
  if (!/^\d+(\.\d{1,2})?$/.test(form.value.base_price.trim())) errors.value.base_price = '请输入有效金额，最多两位小数'
  const g = Number(form.value.max_guests)
  if (!Number.isInteger(g) || g < 1 || g > 20) errors.value.max_guests = '1–20 的整数'
  if (form.value.area && !(Number(form.value.area) > 0 && Number(form.value.area) <= 9999)) errors.value.area = '需大于 0 且不超过 9999'
  return Object.keys(errors.value).length === 0
}

async function save() {
  if (!validate() || saving.value) return
  saving.value = true
  try {
    const body = {
      name: form.value.name.trim(),
      description: form.value.description.trim(),
      base_price: form.value.base_price.trim(),
      max_guests: Number(form.value.max_guests),
      area: form.value.area ? Number(form.value.area) : null,
      amenities: form.value.amenities,
      features: form.value.features,
    }
    if (editing.value) {
      await api.updateRoomType(editing.value.id, body)
      toast.success('房型已更新')
    } else {
      await api.createRoomType(hotelId(), body)
      toast.success('房型已创建')
    }
    editOpen.value = false
    await load()
  } catch (e) {
    reportError(e, '保存失败')
  } finally {
    saving.value = false
  }
}

// ---- 启用 / 停用 ----
const statusBusy = ref<number | null>(null)

async function toggleStatus(t: RoomType) {
  if (statusBusy.value !== null) return
  statusBusy.value = t.id
  try {
    await api.setRoomTypeStatus(t.id, t.status === 'active' ? 'inactive' : 'active')
    toast.success(t.status === 'active' ? '房型已停用' : '房型已启用')
    await load()
  } catch (e) {
    reportError(e, '操作失败')
  } finally {
    statusBusy.value = null
  }
}

const canSubmit = computed(() => form.value.name.trim() !== '' && form.value.base_price.trim() !== '')

onMounted(async () => {
  await loadHotels()
  load()
})
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>房型</h1>
        <p class="desc">{{ hotel?.name }} · 共 {{ types.length }} 个房型（含停用）</p>
      </div>
      <Button variant="primary" @click="openCreate"><Plus :size="14" />新增房型</Button>
    </div>

    <p class="hint text-secondary text-sm">
      创建并启用房型后，
      <RouterLink :to="{ name: 'manager-rooms', params: { hotelId: props.hotelId } }">继续添加客房</RouterLink>，
      再到 <RouterLink :to="{ name: 'manager-hotel', params: { hotelId: props.hotelId } }">酒店设置上架</RouterLink>。
    </p>

    <div class="toolbar">
      <div class="row wrap">
        <span class="text-sm text-secondary">
          启用 <span class="num">{{ activeCount }}</span> · 停用 <span class="num">{{ types.length - activeCount }}</span>
        </span>
        <template v-if="selected.length">
          <span class="text-sm text-secondary">已选 <span class="num">{{ selected.length }}</span> 个</span>
          <Button size="sm" :disabled="batchBusy" @click="batchStatus('inactive')">批量停用</Button>
          <Button size="sm" :disabled="batchBusy" @click="batchStatus('active')">批量启用</Button>
          <button type="button" class="link-btn" @click="selected = []">清除</button>
        </template>
      </div>
      <span class="text-sm text-tertiary">启用中的房型才会展示给顾客</span>
    </div>

    <div v-if="loading"><Loading text="正在加载房型…" /></div>
    <EmptyState v-else-if="types.length === 0" title="还没有房型" description="房型是顾客预订的单位，例如「豪华大床房」。">
      <Button variant="primary" size="sm" @click="openCreate">新增房型</Button>
    </EmptyState>

    <div v-else class="table-wrap">
      <Table>
        <template #head>
          <tr>
            <th class="select-col">
              <input
                type="checkbox"
                class="row-check"
                :checked="allSelected"
                :indeterminate="selected.length > 0 && !allSelected"
                aria-label="全选房型"
                @change="toggleAll"
              />
            </th>
            <th>名称</th>
            <th>基础价格 / 晚</th>
            <th>可住</th>
            <th>面积</th>
            <th>配置</th>
            <th>状态</th>
            <th class="text-right">操作</th>
          </tr>
        </template>
        <tr v-for="t in types" :key="t.id">
          <td class="select-col">
            <input
              type="checkbox"
              class="row-check"
              :checked="selected.includes(t.id)"
              :aria-label="`选择 ${t.name}`"
              @change="toggleOne(t.id)"
            />
          </td>
          <td>
            <div class="cell-main">{{ t.name }}</div>
            <div class="cell-sub clamp">{{ t.description || '—' }}</div>
          </td>
          <td class="num">{{ formatMoney(t.base_price) }}</td>
          <td class="num">{{ t.max_guests }} 人</td>
          <td class="num">{{ t.area ? `${t.area} m²` : '—' }}</td>
          <td class="cell-sub" style="max-width: 260px">{{ labelList([...t.amenities, ...t.features], { ...AMENITY_LABELS, ...FEATURE_LABELS }).join(' · ') || '—' }}</td>
          <td><Tag :tone="ROOM_TYPE_STATUS[t.status].tone" dot>{{ ROOM_TYPE_STATUS[t.status].label }}</Tag></td>
          <td class="text-right">
            <div class="row actions">
              <Button size="sm" variant="ghost" :disabled="statusBusy === t.id" @click="toggleStatus(t)">{{ t.status === 'active' ? '停用' : '启用' }}</Button>
              <Button size="sm" variant="ghost" @click="openEdit(t)">编辑</Button>
            </div>
          </td>
        </tr>
      </Table>
    </div>

    <Modal :open="editOpen" :title="isEdit ? '编辑房型' : '新增房型'" width="600px" :close-on-backdrop="!saving" @close="editOpen = false">
      <div class="form-grid">
        <Input v-model="form.name" label="名称" required :maxlength="100" placeholder="例如：豪华大床房" />
        <Input v-model="form.base_price" label="基础价格（元 / 晚）" required placeholder="328.00" :error="errors.base_price" inputmode="decimal" />
        <Input v-model="form.max_guests" label="最多入住人数" required :error="errors.max_guests" inputmode="numeric" />
        <Input v-model="form.area" label="面积（㎡，选填）" :error="errors.area" inputmode="decimal" />
        <div class="span-2">
          <Textarea v-model="form.description" label="描述" :rows="3" :maxlength="2000" placeholder="请输入床型、空间与配套介绍" />
        </div>

        <fieldset class="span-2 check-group">
          <legend>设施</legend>
          <div class="check-grid">
            <label v-for="a in AMENITIES" :key="a" class="check">
              <input type="checkbox" :checked="form.amenities.includes(a)" @change="toggle(form.amenities, a)" />
              {{ AMENITY_LABELS[a] }}
            </label>
          </div>
        </fieldset>

        <fieldset class="span-2 check-group">
          <legend>房间特征</legend>
          <div class="check-grid">
            <label v-for="f in FEATURES" :key="f" class="check">
              <input type="checkbox" :checked="form.features.includes(f)" @change="toggle(form.features, f)" />
              {{ FEATURE_LABELS[f] }}
            </label>
          </div>
        </fieldset>
      </div>
      <p v-if="isEdit" class="text-xs text-tertiary" style="margin-top: 12px">修改价格只影响之后创建的订单，已有订单金额不变。</p>
      <template #footer>
        <Button :disabled="saving" @click="editOpen = false">取消</Button>
        <Button variant="primary" :disabled="saving || !canSubmit" @click="save">{{ saving ? '保存中…' : '保存' }}</Button>
      </template>
    </Modal>
  </div>
</template>

<style scoped>
.hint { margin-bottom: 16px; }
.clamp { max-width: 280px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.actions { justify-content: flex-end; gap: 6px; }

.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px 16px; }
.span-2 { grid-column: span 2; }

.check-group {
  margin: 0;
  padding: 10px 14px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
}
.check-group legend { padding: 0 4px; font-size: 12px; color: var(--text-secondary); }
.check-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(120px, 1fr)); gap: 8px 16px; }
.check { display: inline-flex; align-items: center; gap: 6px; font-size: 13px; }
.check input { margin: 0; accent-color: var(--accent); }

.select-col { width: 40px; }
.row-check { width: 14px; height: 14px; margin: 0; accent-color: var(--accent); }
.link-btn { border: 0; padding: 0 4px; background: none; font-size: 13px; color: var(--accent-text); }
.link-btn:hover { text-decoration: underline; text-underline-offset: 3px; }

@media (max-width: 560px) {
  .form-grid { grid-template-columns: 1fr; }
  .span-2 { grid-column: auto; }
}
</style>
