<script setup lang="ts">
import { computed } from 'vue'
import { Moon, Sun } from '@lucide/vue'
import { useTheme } from '../lib/theme'

withDefaults(
  defineProps<{
    compact?: boolean
  }>(),
  {
    compact: false,
  },
)

const { isDark, toggleTheme } = useTheme()

const ariaLabel = computed(() =>
  isDark.value ? 'Aktifkan mode terang' : 'Aktifkan mode gelap',
)
</script>

<template>
  <button
    type="button"
    role="switch"
    class="theme-switch"
    :class="[{ 'is-light': !isDark, compact }]"
    :aria-checked="!isDark"
    :aria-label="ariaLabel"
    :title="ariaLabel"
    @click="toggleTheme"
  >
    <span class="switch-track" aria-hidden="true">
      <span class="switch-thumb"></span>
      <span class="switch-icon icon-moon">
        <Moon :size="compact ? 12 : 13" :stroke-width="2.2" />
      </span>
      <span class="switch-icon icon-sun">
        <Sun :size="compact ? 12 : 13" :stroke-width="2.2" />
      </span>
    </span>
  </button>
</template>

<style scoped>
.theme-switch {
  appearance: none;
  border: none;
  background: transparent;
  padding: 0;
  margin: 0;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  outline: none;
  flex-shrink: 0;
}

.switch-track {
  position: relative;
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  width: 52px;
  height: 27px;
  padding: 2.5px;
  border-radius: 999px;
  background: var(--surface-inset);
  border: 1px solid var(--border);
  box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.16);
  transition:
    background 0.28s cubic-bezier(0.22, 1, 0.36, 1),
    border-color 0.25s ease,
    box-shadow 0.25s ease;
}

.theme-switch.compact .switch-track {
  width: 46px;
  height: 24px;
  padding: 2px;
}

.theme-switch:hover .switch-track {
  border-color: var(--border-strong);
}

.theme-switch:focus-visible .switch-track {
  border-color: var(--accent-bright);
  box-shadow:
    inset 0 1px 2px rgba(0, 0, 0, 0.12),
    0 0 0 3px rgba(37, 99, 235, 0.24);
}

.switch-thumb {
  position: absolute;
  top: 2.5px;
  left: 2.5px;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  background: linear-gradient(145deg, #0c1d3d 0%, #2563eb 140%);
  border: 1px solid rgba(125, 211, 252, 0.42);
  box-shadow:
    0 2px 6px rgba(0, 0, 0, 0.38),
    0 0 0 1px rgba(37, 99, 235, 0.16);
  transform: translateX(0);
  transition:
    transform 0.32s cubic-bezier(0.34, 1.4, 0.64, 1),
    background 0.28s ease,
    border-color 0.28s ease,
    box-shadow 0.28s ease;
}

.theme-switch.compact .switch-thumb {
  top: 2px;
  left: 2px;
  width: 18px;
  height: 18px;
}

.theme-switch.is-light .switch-track {
  background: #e3ecf7;
  border-color: rgba(10, 26, 52, 0.14);
  box-shadow: inset 0 1px 3px rgba(10, 26, 52, 0.08);
}

.theme-switch.is-light .switch-thumb {
  transform: translateX(25px);
  background: linear-gradient(145deg, #ffffff 0%, #f1f6fd 100%);
  border-color: rgba(37, 99, 235, 0.3);
  box-shadow:
    0 2px 8px rgba(10, 26, 52, 0.16),
    0 1px 2px rgba(10, 26, 52, 0.08);
}

.theme-switch.is-light.compact .switch-thumb {
  transform: translateX(22px);
}

.switch-icon {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  transition:
    color 0.25s ease,
    transform 0.32s cubic-bezier(0.22, 1, 0.36, 1),
    opacity 0.25s ease;
}

.icon-moon {
  color: #7dd3fc;
  transform: scale(1) rotate(0deg);
}

.icon-sun {
  color: var(--text-subtle);
  opacity: 0.72;
  transform: scale(0.88) rotate(-25deg);
}

.theme-switch.is-light .icon-moon {
  color: #6b829e;
  opacity: 0.72;
  transform: scale(0.88) rotate(22deg);
}

.theme-switch.is-light .icon-sun {
  color: #d97706;
  opacity: 1;
  transform: scale(1) rotate(0deg);
}

@media (prefers-reduced-motion: reduce) {
  .switch-track,
  .switch-thumb,
  .switch-icon {
    transition: none;
  }
}
</style>
