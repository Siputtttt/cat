<script setup lang="ts">
defineProps<{
  isBlankHome?: boolean
  title?: string
  subtitle?: string
}>()
</script>

<template>
  <section v-if="isBlankHome" class="empty-canvas" aria-label="Ringkasan admin"></section>
  <section v-else class="admin-shell">
    <h2>{{ title }}</h2>
    <p v-if="subtitle">{{ subtitle }}</p>
  </section>
</template>

<style scoped>
.empty-canvas {
  min-height: calc(100vh - 84px);
}

.admin-shell {
  width: 100%;
  padding: 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

h2 {
  margin: 0;
  font-size: 1.05rem;
  font-weight: 700;
  letter-spacing: -0.015em;
}

p {
  margin: 4px 0 0;
  color: var(--text-muted);
  font-size: 0.84rem;
}
</style>
