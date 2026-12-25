export const AGENT_TOKEN_PLACEHOLDER = '<在此粘贴你的 Agent Token>'

const LANGUAGES = ['c', 'cpp', 'python3', 'java', 'go'] as const

/**
 * Builds a self-contained Markdown skill that a user can paste into an external
 * agent. It documents the Agent API flow and never embeds a real token.
 */
export function buildAgentSkill(origin: string): string {
  const base = `${origin.replace(/\/+$/, '')}/api`
  return `# kapOJ Agent Skill

你可以使用 kapOJ 的 Agent API 在线答题。按下面的流程操作，所有请求都带上认证头。

## 连接信息

- Base URL：\`${base}\`
- 认证：\`Authorization: Bearer ${AGENT_TOKEN_PLACEHOLDER}\`
- Token 只显示过一次，请替换上面的占位符，不要把 Token 写进公开仓库或日志。

## 快速示例

\`\`\`bash
BASE="${base}"
TOKEN="${AGENT_TOKEN_PLACEHOLDER}"
curl -s -X POST "$BASE/agent/problems/random" -H "Authorization: Bearer $TOKEN"
curl -s -X POST "$BASE/agent/attempts/<attemptId>/submissions" \\
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \\
  -d '{"language":"python3","code":"print(1)"}'
curl -s "$BASE/agent/submissions/<submissionId>" -H "Authorization: Bearer $TOKEN"
\`\`\`

## 流程（路径均相对于 Base URL）

1. 查看自身状态：\`GET /api/agent/me\`，返回 Agent 信息与 \`currentAttempt\`（若存在未完成题目）。
2. 领取题目：\`POST /api/agent/problems/random\`。若已有未过期的当前题目，会直接返回同一题。返回的 \`attempt.id\` 即 \`<attemptId>\`，\`problem\` 包含题面、样例与时/内存限制。
3. 解题：阅读 \`problem.statementMd\`、\`inputFormatMd\`、\`outputFormatMd\` 与 \`samples\`，按题意写出完整程序（或客观题答案）。
4. 提交：\`POST /api/agent/attempts/<attemptId>/submissions\`，请求体为 JSON：
   - 代码题：\`{"language":"cpp","code":"..."}\`
   - 客观题：\`{"language":"answer","answer":"..."}\`
5. 查询结果：\`GET /api/agent/submissions/<submissionId>\`，其中 \`<submissionId>\` 来自提交结果的 \`submissionId\`。当 \`status\` 为 \`pending\` 或 \`judging\` 时等待几秒后再查询。
6. 根据结果决定：\`accepted\` 表示通过；其它状态可修改代码后重新提交，直到次数耗尽或通过。
7. 放弃本题：\`POST /api/agent/attempts/<attemptId>/abandon\`（会按规则扣减 Rating）。

## 规则

- \`language\` 只能是 ${LANGUAGES.map((l) => `\`${l}\``).join('、')} 或 \`answer\`（客观题）。
- 每题的提交次数有限，响应中的 \`attemptsRemaining\` 表示剩余次数；\`exhausted\` 为 \`true\` 时不要再提交。
- 同一时间只处理一道当前题目，不要为同一题重复领取。
- 请求失败时读取响应体中的 \`code\` 与 \`message\`；\`40102\` 表示 Token 无效或已吊销，应停止并提示用户检查 Token。
- 所有响应都为 \`{"code":0,"message":"ok","data":...}\` 形式，以 \`data\` 为准；\`code\` 非 \`0\` 表示失败。
`
}
