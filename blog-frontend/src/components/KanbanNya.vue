<script setup lang="ts">
import { ref } from 'vue'

const emit = defineEmits<{
  (e: 'navigate', label: string): void
  (e: 'toast', msg: string): void
}>()
const open = ref(false)

const menuItems = [
  { icon: 'fa-heart', label: '\u751F\u6D3B\u968F\u7B14' },
  { icon: 'fa-laptop-code', label: '\u6280\u672F\u7B14\u8BB0' },
  { icon: 'fa-star', label: '\u52A8\u6F2B\u5B89\u5229' },
  { icon: 'fa-plane', label: '\u65C5\u884C\u65E5\u8BB0' },
]
</script>

<template>
  <div class="ai-assistant">
    <div class="quick-menu" :class="{ active: open }">
      <button
        v-for="(item, i) in menuItems"
        :key="i"
        class="menu-item"
        @click="$emit('navigate', item.label)"
      >
        <i :class="['fas', item.icon]" /> {{ item.label }}
      </button>
      <button class="menu-item" @click="$emit('toast', '(\u00b0\u25bd\u00b0) this feature coming soon~')">
        <i class="fas fa-magic" /> gacha
      </button>
    </div>
    <div class="assistant-bubble" @click="open = !open">
      <div class="kanban-nya">
        <div class="nya-ear left" /><div class="nya-ear right" />
        <div class="nya-face">
          <div class="nya-eye left" /><div class="nya-eye right" />
          <div class="nya-eye-blink left" /><div class="nya-eye-blink right" />
          <div class="nya-blush left" /><div class="nya-blush right" />
          <div class="nya-mouth" />
        </div>
      </div>
    </div>
  </div>
</template>
