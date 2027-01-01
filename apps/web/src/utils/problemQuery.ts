export type ProblemScope = 'public' | 'mine' | 'all'

/** The API ANDs at most this many tag filters. */
export const MAX_TAG_FILTERS = 10

export interface ProblemQuery {
  keyword: string
  tags: string[]
  difficultyMin: number | null
  difficultyMax: number | null
  scope: ProblemScope | ''
  page: number
}

function first(v: unknown): string {
  const x = Array.isArray(v) ? v[0] : v
  return typeof x === 'string' ? x : ''
}

function integer(v: unknown): number | null {
  const s = first(v)
  return /^-?\d+$/.test(s) ? Number(s) : null
}

/** Keeps only integer scores on the 1-100 difficulty scale. */
function difficulty(v: unknown): number | null {
  const n = integer(v)
  return n !== null && n >= 1 && n <= 100 ? n : null
}

/** Keeps only integer scores on the 1-100 difficulty scale. */
function validDifficulty(n: number | null): number | null {
  return typeof n === 'number' && Number.isInteger(n) && n >= 1 && n <= 100 ? n : null
}

/** Reads `tags=a,b` and the legacy single `tag`, dropping blanks and duplicates. */
function tagList(q: Record<string, unknown>): string[] {
  const raw = [first(q.tags), first(q.tag)].join(',')
  const out: string[] = []
  for (const part of raw.split(',')) {
    const t = part.trim()
    if (t && !out.includes(t)) out.push(t)
  }
  return out.slice(0, MAX_TAG_FILTERS)
}

function ascendingRange(min: number | null, max: number | null): [number | null, number | null] {
  return min !== null && max !== null && min > max ? [max, min] : [min, max]
}

/** Reads the problem list filters from a route query, falling back to defaults. */
export function parseProblemQuery(q: Record<string, unknown>): ProblemQuery {
  const page = integer(q.page)
  const rangeMin = difficulty(q.difficultyMin)
  const rangeMax = difficulty(q.difficultyMax)
  // Old links used the exact `difficulty` parameter. It now means the same
  // exact score on the 1-100 scale, so turn it into a single-value range.
  const legacyExact = rangeMin === null && rangeMax === null ? difficulty(q.difficulty) : null
  const [difficultyMin, difficultyMax] = ascendingRange(
    rangeMin ?? legacyExact,
    rangeMax ?? legacyExact,
  )
  const rawScope = first(q.scope)
  const scope: ProblemQuery['scope'] =
    rawScope === 'public' || rawScope === 'mine' || rawScope === 'all' ? rawScope : ''
  return {
    keyword: first(q.keyword),
    tags: tagList(q),
    difficultyMin,
    difficultyMax,
    scope,
    page: page !== null && page >= 1 ? page : 1,
  }
}

/** Builds a route query that leaves out default values. */
export function toRouteQuery(q: ProblemQuery): Record<string, string> {
  const out: Record<string, string> = {}
  const [difficultyMin, difficultyMax] = ascendingRange(
    validDifficulty(q.difficultyMin),
    validDifficulty(q.difficultyMax),
  )
  if (q.keyword) out.keyword = q.keyword
  if (q.tags.length) out.tags = q.tags.join(',')
  if (difficultyMin !== null) out.difficultyMin = String(difficultyMin)
  if (difficultyMax !== null) out.difficultyMax = String(difficultyMax)
  if (q.scope) out.scope = q.scope
  if (q.page > 1) out.page = String(q.page)
  return out
}
