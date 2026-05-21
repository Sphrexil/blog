---
// src/components/StickerPicker.vue
// 表情贴纸子组件，嵌入 CommentSection
const STICKERS = [
  '(✧ω✧)', '(>ω<)', '(ﾉ◕ヮ◕)ﾉ', '໒(⊙ᴗ⊙)७',
  '(｡♥‿♥｡)', '٩(ˊωˋ*)و', '(*≧ω≦)', '(ﾉ｀□´)ﾉ', '(=^・ω・^=)',
];
const emit = defineEmits<{ (e: 'insert', sticker: string): void }>();
---

<template>
  <div class="sticker-picker">
    <button
      v-for="(s, i) in STICKERS"
      :key="i"
      class="sticker-btn"
      :style="{ '--rot': `${(i % 3 - 1) * 10}deg` }"
      @click="emit('insert', s)"
    >{{ s }}</button>
  </div>
</template>
