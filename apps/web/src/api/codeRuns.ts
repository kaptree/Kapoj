import { http } from './client'
import type { CodeRunCreated, CodeRunDetail, CodeRunListItem, CodeRunMode, Page } from './types'

export interface CreateCodeRunInput {
  language: string
  code: string
  mode: CodeRunMode
  stdin?: string
  expectedOutput?: string
  contestId?: number
}

export interface ListCodeRunsQuery {
  problemId?: number
  contestId?: number
  page?: number
  pageSize?: number
}

/** Queues a custom-input or public-sample run; never creates a submission. */
export const createCodeRun = (problemId: number | string, input: CreateCodeRunInput) =>
  http.post<CodeRunCreated>(`/problems/${problemId}/runs`, input)

/** Fetches one run owned by the current user. */
export const getCodeRun = (id: number | string) => http.get<CodeRunDetail>(`/runs/${id}`)

/** Lists the current user's run history. */
export const listCodeRuns = (q: ListCodeRunsQuery = {}) =>
  http.get<Page<CodeRunListItem>>('/runs', {
    params: {
      problemId: q.problemId,
      contestId: q.contestId,
      page: q.page,
      page_size: q.pageSize,
    },
  })
