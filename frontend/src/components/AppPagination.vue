<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'

const props = withDefaults(
  defineProps<{
    total: number
    limit: number | 'all'
    offset: number
    limitOptions?: number[]
    showAll?: boolean
    itemLabel?: string
    disabled?: boolean
  }>(),
  {
    limitOptions: () => [5, 10, 20, 25, 50, 100],
    showAll: true,
    itemLabel: 'data',
    disabled: false,
  },
)

const emit = defineEmits<{
  (e: 'update:offset', value: number): void
  (e: 'update:limit', value: number | 'all'): void
}>()

const isAll = computed(() => props.limit === 'all')
const safeLimit = computed(() => (isAll.value ? Math.max(1, props.total) : Math.max(1, Number(props.limit))))
const totalPages = computed(() => (isAll.value ? 1 : Math.max(1, Math.ceil(props.total / safeLimit.value))))
const currentPage = computed(() =>
  isAll.value ? 1 : Math.min(totalPages.value, Math.floor(Math.max(0, props.offset) / safeLimit.value) + 1),
)

const normalizedLimitOptions = computed(() => {
  const unique = new Set(props.limitOptions.filter((n) => n > 0))
  if (typeof props.limit === 'number' && props.limit > 0) {
    unique.add(props.limit)
  }
  return [...unique].sort((a, b) => a - b)
})

const rangeStart = computed(() => (props.total === 0 ? 0 : isAll.value ? 1 : Math.min(props.offset + 1, props.total)))
const rangeEnd = computed(() => (isAll.value ? props.total : Math.min(props.offset + safeLimit.value, props.total)))

const canPrev = computed(() => currentPage.value > 1 && !props.disabled)
const canNext = computed(() => currentPage.value < totalPages.value && !props.disabled)

type PageToken = number | 'ellipsis-left' | 'ellipsis-right'

const pageTokens = computed<PageToken[]>(() => {
  const totalP = totalPages.value
  const curr = currentPage.value
  if (totalP <= 7) {
    return Array.from({ length: totalP }, (_, i) => i + 1)
  }

  const tokens: PageToken[] = [1]
  const start = Math.max(2, curr - 1)
  const end = Math.min(totalP - 1, curr + 1)

  if (start > 2) tokens.push('ellipsis-left')
  for (let p = start; p <= end; p++) tokens.push(p)
  if (end < totalP - 1) tokens.push('ellipsis-right')
  tokens.push(totalP)
  return tokens
})

function goToPage(page: number) {
  if (props.disabled || isAll.value) return
  const clamped = Math.min(Math.max(1, page), totalPages.value)
  const nextOffset = (clamped - 1) * safeLimit.value
  if (nextOffset !== props.offset) {
    emit('update:offset', nextOffset)
  }
}

function onLimitChange(event: Event) {
  if (props.disabled) return
  const raw = (event.target as HTMLSelectElement).value
  if (raw === 'all') {
    if (props.limit !== 'all') emit('update:limit', 'all')
    return
  }
  const nextLimit = Number(raw)
  if (!Number.isFinite(nextLimit) || nextLimit <= 0 || nextLimit === props.limit) return
  emit('update:limit', nextLimit)
}
</script>

<template>
  <nav v-if="total > 0" class="app-pagination" aria-label="Navigasi halaman">
    <div class="pagination-left">
      <label class="limit-picker">
        <span>Tampilkan</span>
        <select
          class="limit-select tabular-nums"
          :value="isAll ? 'all' : safeLimit"
          :disabled="disabled"
          aria-label="Jumlah data per halaman"
          @change="onLimitChange"
        >
          <option v-for="opt in normalizedLimitOptions" :key="opt" :value="opt">
            {{ opt }}
          </option>
          <option v-if="showAll" value="all">All</option>
        </select>
      </label>

      <span class="page-info tabular-nums">
        Menampilkan <strong>{{ rangeStart }}–{{ rangeEnd }}</strong> dari <strong>{{ total }}</strong> {{ itemLabel }}
      </span>
    </div>

    <div v-if="totalPages > 1" class="page-controls">
      <button
        type="button"
        class="page-btn icon-only"
        :disabled="!canPrev"
        aria-label="Halaman sebelumnya"
        @click="goToPage(currentPage - 1)"
      >
        <ChevronLeft :size="15" :stroke-width="2" aria-hidden="true" />
      </button>

      <template v-for="token in pageTokens" :key="String(token)">
        <span v-if="typeof token === 'string'" class="page-ellipsis" aria-hidden="true">…</span>
        <button
          v-else
          type="button"
          class="page-btn tabular-nums"
          :class="{ active: token === currentPage }"
          :disabled="disabled"
          :aria-label="`Halaman ${token}`"
          :aria-current="token === currentPage ? 'page' : undefined"
          @click="goToPage(token)"
        >
          {{ token }}
        </button>
      </template>

      <button
        type="button"
        class="page-btn icon-only"
        :disabled="!canNext"
        aria-label="Halaman berikutnya"
        @click="goToPage(currentPage + 1)"
      >
        <ChevronRight :size="15" :stroke-width="2" aria-hidden="true" />
      </button>
    </div>
  </nav>
</template>

<style scoped>
.app-pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
  flex-wrap: wrap;
}

.pagination-left {
  display: inline-flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}

.limit-picker {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 0.8rem;
  color: var(--text-muted);
}

.limit-select {
  min-width: 68px;
  height: 32px;
  padding: 0 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
}

.limit-select:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.limit-select:disabled {
  opacity: 0.5;
  cursor: default;
}

.page-info {
  font-size: 0.8rem;
  color: var(--text-muted);
}

.page-info strong {
  font-weight: 600;
  color: var(--text);
}

.page-controls {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}

.page-btn {
  min-width: 32px;
  height: 32px;
  padding: 0 9px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font: inherit;
  font-size: 0.78rem;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.page-btn.icon-only {
  width: 32px;
  padding: 0;
}

.page-btn:hover:not(:disabled):not(.active) {
  background: var(--surface-muted);
}

.page-btn.active {
  border-color: var(--accent-border);
  background: var(--accent-soft);
  color: var(--accent-light);
}

.page-btn:disabled {
  opacity: 0.45;
  cursor: default;
}

.page-btn:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}

.page-ellipsis {
  min-width: 22px;
  text-align: center;
  font-size: 0.8rem;
  color: var(--text-subtle);
  user-select: none;
}

@media (max-width: 640px) {
  .app-pagination {
    flex-direction: column;
    align-items: center;
    text-align: center;
  }

  .pagination-left {
    flex-direction: column;
    gap: 8px;
  }
}
</style>
