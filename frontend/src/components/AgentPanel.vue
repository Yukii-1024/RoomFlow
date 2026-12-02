<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type AgentMessage, type AgentStatus, type ChatResponse, type QuoteRequest, type StayOption } from '@/api'
import { useAuth } from '@/stores/auth'
import { agentOpen as open } from '@/stores/agent'
import { MessageSquareText, X } from 'lucide-vue-next'
import { formatMoney } from '@/utils/format'
import { errorMessage } from '@/utils/error'
import { BOOKING_STATUS } from '@/utils/status'
import BookingConfirmation from './BookingConfirmation.vue'
import StayOptionCard from './StayOptionCard.vue'
import Button from './ui/Button.vue'

interface Entry extends AgentMessage { id: number; result?: ChatResponse }
const auth = useAuth()
const route = useRoute()
const router = useRouter()
const checking = ref(false)
const status = ref<AgentStatus | null>(null)
const error = ref('')
const input = ref('')
const pending = ref('')
const busy = ref(false)
const entries = ref<Entry[]>([])
const messagesEnd = ref<HTMLElement | null>(null)
const request = ref<QuoteRequest | null>(null)
const useHotelScope = ref(true)
const manager = computed(() => auth.hasRole('manager'))
const routeHotelID = computed(() => {
  const value = Number(route.params.hotelId)
  return manager.value && Number.isSafeInteger(value) && value > 0 ? value : undefined
})
const hotelID = computed(() => useHotelScope.value ? routeHotelID.value : undefined)
let entryID = 0
let generation = 0
let controller: AbortController | null = null
let statusController: AbortController | null = null

function stop(showMessage = true) {
  generation++
  controller?.abort()
  controller = null
  if (busy.value) {
    input.value = pending.value
    if (showMessage) error.value = '已停止查询，未创建任何订单。'
  }
  busy.value = false
  pending.value = ''
}

function clear() {
  stop(false)
  entries.value = []
  input.value = ''
  error.value = ''
}

watch(() => auth.user.value?.id, () => {
  clear()
  statusController?.abort()
  status.value = null
  checking.value = false
  request.value = null
  open.value = false
})
watch(hotelID, () => { clear() })
onBeforeUnmount(() => { stop(false); statusController?.abort() })

async function checkStatus() {
  if (!auth.isLoggedIn.value) return
  statusController?.abort()
  const c = new AbortController()
  statusController = c
  checking.value = true
  error.value = ''
  try {
    const result = await api.agentStatus(c.signal)
    if (!c.signal.aborted) status.value = result
  } catch (e) {
    if (!c.signal.aborted) {
      status.value = null
      error.value = errorMessage(e, '无法读取 Agent 配置状态')
    }
  } finally {
    if (!c.signal.aborted) checking.value = false
  }
}

// 面板由应用外壳的入口按钮打开；首次打开时检查模型配置
watch(open, (v) => {
  if (v && !status.value && !checking.value) void checkStatus()
})

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && open.value && request.value === null) open.value = false
}
onMounted(() => document.addEventListener('keydown', onKey))
onBeforeUnmount(() => document.removeEventListener('keydown', onKey))

function onComposeKey(e: KeyboardEvent) {
  // Ctrl+Enter 发送，Enter 保留换行
  if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
    e.preventDefault()
    void send()
  }
}

function login() {
  open.value = false
  void router.push({ name: 'login', query: { redirect: route.fullPath } })
}

async function send() {
  const text = input.value.trim()
  if (!text || busy.value || !status.value?.enabled || text.length > 4000) return
  const current = ++generation
  controller = new AbortController()
  const signal = controller.signal
  const history = entries.value.slice(-16).map(({ role, content }) => ({ role, content }))
  pending.value = text
  input.value = ''
  busy.value = true
  error.value = ''
  try {
    const result = await api.agentChat({ message: text, history, hotel_id: hotelID.value }, signal)
    if (current !== generation) return
    entries.value = [...entries.value, { id: ++entryID, role: 'user' as const, content: text },
      { id: ++entryID, role: 'assistant' as const, content: result.reply, result }].slice(-16)
    await nextTick()
    messagesEnd.value?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
  } catch (e) {
    if (current === generation && !signal.aborted) {
      error.value = errorMessage(e, 'Agent 查询失败')
      input.value = text
    }
  } finally {
    if (current === generation) {
      busy.value = false
      pending.value = ''
      controller = null
    }
  }
}

function choose(option: StayOption) {
  if (busy.value || !auth.hasRole('customer')) return
  open.value = false
  request.value = { hotel_id: option.hotel_id, room_type_id: option.room_type_id,
    check_in: option.check_in, check_out: option.check_out, guests: option.guests }
}

function viewOrder(id: number, hotel: number) {
  open.value = false
  void router.push(manager.value
    ? { name: 'manager-bookings', params: { hotelId: hotel }, query: { booking_id: id } }
    : { name: 'booking-detail', params: { bookingId: id } })
}
</script>

<template>
  <Transition name="dock">
    <aside v-if="open" class="dock" role="complementary" :aria-label="manager ? '管理 Agent' : '住宿 Agent'">
      <header class="dock-head">
        <MessageSquareText :size="16" :stroke-width="1.75" class="text-tertiary" />
        <div class="grow">
          <h2>{{ manager ? '管理助手' : '住宿助手' }}</h2>
          <p class="dock-sub">{{ manager ? '所属酒店与订单的只读查询' : '查找住宿方案、查询本人订单' }}</p>
        </div>
        <button type="button" class="dock-close" aria-label="关闭助手" title="关闭（Esc）" @click="open = false">
          <X :size="16" />
        </button>
      </header>

      <div v-if="!auth.isLoggedIn.value" class="dock-empty">
        <p>登录后可以使用当前账号的酒店与订单查询功能。</p>
        <Button variant="primary" size="sm" @click="login">前往登录</Button>
      </div>

      <template v-else>
        <div class="dock-status" role="status">
          <i class="status-dot" :class="{ 'status-dot--on': status?.enabled, 'status-dot--busy': checking }" />
          <span class="grow">{{ checking ? '正在检查模型配置…' : status?.message ?? 'Agent 暂不可用' }}</span>
          <button type="button" class="link-btn" :disabled="checking || busy" @click="checkStatus">重新检查</button>
        </div>

        <div class="dock-body">
          <label v-if="manager && routeHotelID" class="scope">
            <input v-model="useHotelScope" type="checkbox" />
            <span>限定当前酒店 #{{ routeHotelID }}<span class="text-tertiary">（切换范围会清空会话）</span></span>
          </label>
          <p v-else-if="manager" class="hint">查询范围：当前账号所属酒店；无需先选择酒店。</p>

          <div v-if="!entries.length && !pending" class="intro">
            <p class="intro-title">可以这样问</p>
            <p class="hint">{{ manager
              ? '列出我的酒店；查看我所属酒店本周入住的已确认订单。'
              : '想去杭州，7 月 20 日入住、7 月 22 日退房，2 人，希望安静且每晚不超过 500 元。也可以说“查看我的订单”。请写明实际年份和日期。' }}</p>
            <p class="hint">助手只做查询和生成待确认草稿；正式下单需要你在确认窗口核对后点击「确认预订」。支付、取消和数据修改不向助手开放。</p>
          </div>

          <section v-if="entries.length || pending" class="log" aria-label="Agent 会话" aria-live="polite" :aria-busy="busy">
            <article v-for="entry in entries" :key="entry.id" class="msg" :class="{ 'msg--user': entry.role === 'user' }">
              <span class="msg-who">{{ entry.role === 'user' ? '你' : '助手' }}</span>
              <p class="msg-text">{{ entry.content }}</p>
              <div v-if="entry.result" class="msg-extra">
                <StayOptionCard v-for="option in entry.result.options" :key="`${option.hotel_id}-${option.room_type_id}`" :option="option" :disabled="busy" @choose="choose" />
                <template v-if="entry.result.draft">
                  <p class="extra-label">待确认草稿 · 尚未下单</p>
                  <StayOptionCard :option="entry.result.draft" :disabled="busy" @choose="choose" />
                </template>
                <section v-for="(group, index) in entry.result.orders" :key="index" class="orders">
                  <p class="extra-label">{{ group.hotel_id ? `酒店 #${group.hotel_id} · ` : '' }}共 {{ group.total }} 条 · 第 {{ group.page }} 页</p>
                  <p v-if="!group.items.length" class="hint">本页没有符合条件的订单。</p>
                  <button v-for="order in group.items" :key="order.id" type="button" class="order" @click="viewOrder(order.id, order.hotel_id)">
                    <span class="order-top">
                      <span class="grow order-name">{{ order.hotel_name }} · {{ order.room_type_name }}</span>
                      <span class="order-status">{{ BOOKING_STATUS[order.status]?.label ?? order.status }}</span>
                    </span>
                    <span class="order-meta num">
                      <span class="mono">{{ order.booking_no }}</span> · {{ order.check_in }} → {{ order.check_out }} · {{ order.guests }} 位 · {{ formatMoney(order.total_amount) }}
                    </span>
                  </button>
                </section>
                <p v-if="entry.result.tools_used.length" class="tools">已调用：{{ entry.result.tools_used.join('、') }}</p>
              </div>
            </article>
            <article v-if="pending" class="msg msg--user">
              <span class="msg-who">你</span>
              <p class="msg-text">{{ pending }}</p>
            </article>
            <p v-if="pending" class="thinking">正在查询…</p>
            <div ref="messagesEnd" />
          </section>
        </div>

        <form class="compose" @submit.prevent="send">
          <p v-if="error" class="compose-error" role="alert">{{ error }}</p>
          <textarea
            v-model="input"
            class="control compose-input"
            rows="3"
            :maxlength="4000"
            :disabled="busy || !status?.enabled"
            :aria-label="manager ? '描述订单查询需求' : '描述住宿需求或查询订单'"
            placeholder="描述需求，Ctrl+Enter 发送。不要输入支付密码或密钥"
            @keydown="onComposeKey"
          />
          <div class="compose-bar">
            <button type="button" class="link-btn" :disabled="!entries.length && !busy" @click="clear">清空会话</button>
            <span class="grow" />
            <Button v-if="busy" size="sm" @click="stop()">停止查询</Button>
            <Button v-else type="submit" variant="primary" size="sm" :disabled="!status?.enabled || !input.trim()">发送</Button>
          </div>
          <p class="privacy">消息及必要的查询结果会发送给后端配置的模型服务；订单工具只返回摘要，不含联系人、电话和特殊要求。会话只保存在内存中，刷新、退出或换账号即清空。</p>
        </form>
      </template>
    </aside>
  </Transition>
  <BookingConfirmation :request="request" @close="request = null" />
</template>

<style scoped>
/* 右侧停靠面板：覆盖在内容区之上、占满窗口高度，不遮挡左侧导航以外的操作 */
.dock {
  position: fixed;
  top: 0;
  right: 0;
  bottom: 0;
  z-index: 60;
  display: flex;
  flex-direction: column;
  width: 400px;
  max-width: 100vw;
  background: var(--surface);
  border-left: 1px solid var(--border);
  box-shadow: -8px 0 24px rgba(29, 28, 26, 0.08);
}

.dock-head {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 10px;
  height: var(--appbar-h);
  padding: 0 8px 0 16px;
  border-bottom: 1px solid var(--border);
  user-select: none;
}
.dock-head h2 { font-size: 14px; line-height: 1.2; }
.dock-sub { font-size: 12px; color: var(--text-tertiary); line-height: 1.3; }
.dock-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: 0;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--text-tertiary);
}
.dock-close:hover { background: var(--surface-muted); color: var(--text); }

.dock-empty { display: flex; flex-direction: column; align-items: flex-start; gap: 12px; padding: 20px 16px; font-size: 13px; }

.dock-status {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  font-size: 12px;
  color: var(--text-secondary);
  background: var(--surface-hover);
  border-bottom: 1px solid var(--border);
}
.status-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--danger); flex-shrink: 0; }
.status-dot--on { background: var(--success); }
.status-dot--busy { background: var(--text-tertiary); }

.link-btn { border: 0; padding: 0; background: none; font-size: 12px; color: var(--accent-text); }
.link-btn:hover:not(:disabled) { text-decoration: underline; text-underline-offset: 3px; }
.link-btn:disabled { color: var(--text-tertiary); }

.dock-body { flex: 1; min-height: 0; overflow-y: auto; padding: 16px; display: flex; flex-direction: column; gap: 12px; }

.scope { display: flex; align-items: flex-start; gap: 8px; font-size: 13px; }
.scope input { margin: 3px 0 0; accent-color: var(--accent); }
.hint { font-size: 13px; color: var(--text-secondary); line-height: 1.6; }

.intro { display: flex; flex-direction: column; gap: 8px; padding: 12px 14px; border: 1px dashed var(--border-strong); border-radius: var(--radius-lg); }
.intro-title { font-size: 12px; font-weight: 600; color: var(--text-secondary); }

/* 会话：记录式排版，不做聊天气泡；用户消息以浅底色区分 */
.log { display: flex; flex-direction: column; gap: 16px; }
.msg { display: flex; flex-direction: column; gap: 4px; }
.msg--user { padding: 10px 12px; background: var(--surface-muted); border-radius: var(--radius-lg); }
.msg-who { font-size: 12px; font-weight: 600; color: var(--text-tertiary); user-select: none; }
.msg-text { font-size: 14px; line-height: 1.65; white-space: pre-wrap; overflow-wrap: anywhere; }
.msg-extra { display: flex; flex-direction: column; gap: 8px; margin-top: 6px; }
.extra-label { font-size: 12px; font-weight: 600; color: var(--text-secondary); }
.tools { font-size: 12px; color: var(--text-tertiary); }
.thinking { font-size: 12px; color: var(--text-tertiary); }

.orders { display: flex; flex-direction: column; gap: 6px; }
.order {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  background: var(--surface);
  text-align: left;
  transition: border-color 0.12s, background-color 0.12s;
}
.order:hover { border-color: var(--border-strong); background: var(--surface-hover); }
.order-top { display: flex; align-items: baseline; gap: 8px; }
.order-name { font-size: 13px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.order-status { font-size: 12px; color: var(--text-secondary); }
.order-meta { font-size: 12px; color: var(--text-tertiary); }

.compose {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 16px 14px;
  border-top: 1px solid var(--border);
  background: var(--surface);
}
.compose-error { font-size: 13px; color: var(--danger); }
.compose-input { resize: none; }
.compose-bar { display: flex; align-items: center; gap: 8px; }
.privacy { font-size: 11px; line-height: 1.5; color: var(--text-tertiary); }

.dock-enter-active, .dock-leave-active { transition: transform 0.18s ease, opacity 0.18s ease; }
.dock-enter-from, .dock-leave-to { transform: translateX(16px); opacity: 0; }
</style>
