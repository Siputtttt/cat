<script setup lang="ts">
import markLight from '../assets/karsa-mark.png'
import markDark from '../assets/karsa-mark-dark.png'

withDefaults(
  defineProps<{
    size?: number
  }>(),
  {
    size: 28,
  },
)
</script>

<template>
  <span
    class="karsa-mark"
    :style="{ width: `${size}px`, height: `${size}px` }"
    aria-hidden="true"
  >
    <img :src="markLight" alt="" class="mark-img mark-light" width="192" height="192" />
    <img :src="markDark" alt="" class="mark-img mark-dark" width="192" height="192" />
  </span>
</template>

<style scoped>
.karsa-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.mark-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
}

.mark-dark {
  display: none;
}

:global([data-theme='dark']) .mark-light {
  display: none;
}

:global([data-theme='dark']) .mark-dark {
  display: block;
}
</style>
