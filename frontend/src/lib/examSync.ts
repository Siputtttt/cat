export type OptionKey = 'A' | 'B' | 'C' | 'D' | 'E'

export interface PendingAnswerEntry {
  selected_key: OptionKey | null
  is_flagged: boolean
  updated_at: number
}

export type PendingAnswerMap = Record<string, PendingAnswerEntry>

const STORAGE_PREFIX = 'tes_casn_exam_pending_v1:'
const VALID_KEYS = new Set<string>(['A', 'B', 'C', 'D', 'E'])

function storageKey(sessionId: string): string {
  return `${STORAGE_PREFIX}${sessionId}`
}

export function readPendingAnswers(sessionId: string): PendingAnswerMap {
  try {
    const raw = localStorage.getItem(storageKey(sessionId))
    if (!raw) return {}
    const parsed = JSON.parse(raw) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return {}
    }
    const clean: PendingAnswerMap = {}
    for (const [qid, entry] of Object.entries(parsed)) {
      if (!qid || !entry || typeof entry !== 'object') continue
      const item = entry as Partial<PendingAnswerEntry>
      const key =
        typeof item.selected_key === 'string' && VALID_KEYS.has(item.selected_key)
          ? (item.selected_key as OptionKey)
          : null
      clean[qid] = {
        selected_key: key,
        is_flagged: Boolean(item.is_flagged),
        updated_at: typeof item.updated_at === 'number' ? item.updated_at : 0,
      }
    }
    return clean
  } catch {
    return {}
  }
}

export function writePendingAnswers(sessionId: string, map: PendingAnswerMap): void {
  try {
    if (Object.keys(map).length === 0) {
      localStorage.removeItem(storageKey(sessionId))
      return
    }
    localStorage.setItem(storageKey(sessionId), JSON.stringify(map))
  } catch {
    // Ignore storage quota or restricted-mode errors; in-memory sync continues.
  }
}

export function clearPendingAnswers(sessionId: string): void {
  try {
    localStorage.removeItem(storageKey(sessionId))
  } catch {
    // Ignore storage errors.
  }
}

export function removeSyncedPending(
  current: PendingAnswerMap,
  sentSnapshot: PendingAnswerMap,
): PendingAnswerMap {
  const next: PendingAnswerMap = { ...current }
  for (const [qid, sent] of Object.entries(sentSnapshot)) {
    if (next[qid] && next[qid].updated_at === sent.updated_at) {
      delete next[qid]
    }
  }
  return next
}
