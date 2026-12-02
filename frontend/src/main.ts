import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import { appRole } from './app'
import './styles/base.css'

document.title = appRole === 'manager' ? 'RoomFlow 管理端' : 'RoomFlow 顾客端'
createApp(App).use(router).mount('#app')
