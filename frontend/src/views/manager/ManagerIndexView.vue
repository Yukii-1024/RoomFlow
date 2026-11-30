<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Building2, Plus } from 'lucide-vue-next'
import { api, type Hotel } from '@/api'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Modal from '@/components/ui/Modal.vue'
import Tag from '@/components/ui/Tag.vue'
import Table from '@/components/ui/Table.vue'
import Loading from '@/components/ui/Loading.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { HOTEL_STATUS } from '@/utils/status'
import { reportError } from '@/utils/error'
import { toast } from '@/components/ui/toast'

const router = useRouter()
const hotels = ref<Hotel[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    hotels.value = (await api.listManagedHotels()).items
  } catch (e) {
    reportError(e, '加载酒店失败')
  } finally {
    loading.value = false
  }
}

// ---- 新建酒店 ----
const createOpen = ref(false)
const creating = ref(false)
const form = ref({ name: '', city: '', address: '', description: '' })

async function submitCreate() {
  if (!form.value.name.trim() || !form.value.city.trim() || creating.value) return
  creating.value = true
  try {
    const h = await api.createHotel({
      name: form.value.name.trim(),
      city: form.value.city.trim(),
      address: form.value.address.trim(),
      description: form.value.description.trim(),
    })
    toast.success(`已创建「${h.name}」，请继续添加房型和客房后上架`)
    createOpen.value = false
    await router.push({ name: 'manager-dashboard', params: { hotelId: h.id } })
  } catch (e) {
    reportError(e, '创建失败')
  } finally {
    creating.value = false
  }
}

onMounted(load)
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

    <div v-if="loading"><Loading /></div>
    <EmptyState v-else-if="hotels.length === 0" :icon="Building2" title="还没有酒店" description="新建一家酒店开始管理。">
      <Button variant="primary" size="sm" @click="createOpen = true">新建酒店</Button>
    </EmptyState>

    <div v-else class="table-wrap">
      <Table>
        <template #head>
          <tr>
            <th>名称</th>
            <th>城市</th>
            <th>地址</th>
            <th>状态</th>
            <th class="text-right">操作</th>
          </tr>
        </template>
        <tr v-for="h in hotels" :key="h.id">
          <td><strong>{{ h.name }}</strong></td>
          <td>{{ h.city }}</td>
          <td class="text-secondary">{{ h.address || '—' }}</td>
          <td><Tag :tone="HOTEL_STATUS[h.status].tone">{{ HOTEL_STATUS[h.status].label }}</Tag></td>
          <td class="text-right">
            <RouterLink :to="{ name: 'manager-dashboard', params: { hotelId: h.id } }"><Button size="sm">进入管理</Button></RouterLink>
          </td>
        </tr>
      </Table>
    </div>

    <Modal :open="createOpen" title="新建酒店" width="520px" :close-on-backdrop="!creating" @close="createOpen = false">
      <form id="create-hotel-form" class="col" style="gap: 12px" @submit.prevent="submitCreate">
        <Input v-model="form.name" label="酒店名称" required :maxlength="150" placeholder="例如：RoomFlow 西湖酒店" />
        <Input v-model="form.city" label="城市" required :maxlength="100" placeholder="例如：杭州" />
        <Input v-model="form.address" label="地址" :maxlength="255" />
        <Textarea v-model="form.description" label="介绍" :rows="4" :maxlength="5000" />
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
.table-wrap { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-lg); overflow: hidden; }
</style>
