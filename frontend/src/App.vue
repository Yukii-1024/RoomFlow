<script setup lang="ts">
import { RouterView } from 'vue-router'
import Toaster from '@/components/ui/Toaster.vue'
import AgentPanel from '@/components/AgentPanel.vue'
</script>

<template>
  <RouterView />
  <Toaster />
  <AgentPanel />
</template>
