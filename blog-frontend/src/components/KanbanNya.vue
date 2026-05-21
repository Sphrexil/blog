---
// src/components/KanbanNya.vue
// client:idle — AI看板娘 + 分类快速菜单
import { ref } from 'vue';

const open = ref(false);

const menuItems = [
  { icon: 'fa-heart', label: '生活随笔' },
  { icon: 'fa-laptop-code', label: '技术笔记' },
  { icon: 'fa-star', label: '动漫安利' },
  { icon: 'fa-plane', label: '旅行日记' },
];
---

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
      <button class="menu-item" @click="$emit('toast', 'ヾ(◍°∇°◍)ﾉﾞ 这个功能还没开发~')">
        <i class="fas fa-magic" /> 扭蛋机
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
