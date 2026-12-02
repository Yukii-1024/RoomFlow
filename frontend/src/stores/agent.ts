import { ref } from 'vue'

/**
 * Agent 助手停靠面板的开关。面板挂在 App.vue，入口按钮放在各自的应用外壳
 * （顾客端顶栏、管理端侧栏）里，通过这里共享状态。
 */
export const agentOpen = ref(false)

export function toggleAgent() {
  agentOpen.value = !agentOpen.value
}
