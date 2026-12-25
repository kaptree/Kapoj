import { describe, expect, it } from 'vitest'

import { buildAgentSkill, AGENT_TOKEN_PLACEHOLDER } from './skill'

describe('buildAgentSkill', () => {
  const skill = buildAgentSkill('https://oj.example.com')

  it('uses the absolute API base URL so an agent can call it directly', () => {
    expect(skill).toContain('BASE="https://oj.example.com/api"')
    expect(skill).toContain('"$BASE/agent/problems/random"')
    expect(skill).toContain('"$BASE/agent/submissions/<submissionId>"')
  })

  it('documents the full claim → submit → poll flow with the real endpoints', () => {
    expect(skill).toContain('POST /api/agent/problems/random')
    expect(skill).toContain('POST /api/agent/attempts/<attemptId>/submissions')
    expect(skill).toContain('GET /api/agent/submissions/<submissionId>')
    expect(skill).toContain('POST /api/agent/attempts/<attemptId>/abandon')
    expect(skill).toContain('GET /api/agent/me')
  })

  it('lists the supported languages and the objective answer mode', () => {
    for (const lang of ['c', 'cpp', 'python3', 'java', 'go', 'answer']) {
      expect(skill).toContain(`\`${lang}\``)
    }
  })

  it('never embeds a real token and tells the agent to use a placeholder', () => {
    expect(skill).toContain(AGENT_TOKEN_PLACEHOLDER)
    expect(skill).toContain('Authorization: Bearer')
    expect(skill).not.toMatch(/Bearer [A-Za-z0-9_-]{20,}/)
  })

  it('keeps the skill self-contained for a pasted prompt', () => {
    expect(skill.startsWith('# kapOJ Agent Skill')).toBe(true)
    expect(skill).toContain('## 规则')
  })
})
