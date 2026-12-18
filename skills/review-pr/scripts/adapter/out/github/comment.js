'use strict';
// Renders a settled review as the GitHub comment markdown. Model text is untrusted, so every piece
// of it is escaped or put in a code span here.

const { verdictOf, attentionOf } = require('../../../core/domain/review');
const { codeSpan } = require('../../../pkg/markdown');

const ROWS = { structure: '구조', spec: '스펙', tests: '테스트', checklist: 'PR 체크리스트' };
const MARKS = { blocking: '🔴', suggestion: '🟠' };
const AREAS = {
  auth: '인증·권한', money: '돈', data_deletion: '데이터 삭제', secrets: '비밀값·암호화·개인정보', input_boundary: '외부 입력 경계',
};
const TOTALS = { red: '🔴 수정 필요', human: '🟠 사람 확인 필요', orange: '🟠 고치고 머지', green: '🟢 오토머지 가능 (CI 통과 시)' };

// Model text is untrusted: keep it on one line. Code spans render literally, so they stay as
// written; elsewhere neutralize mentions, links, HTML, autolinks, and stray backticks.
function safeText(value, max = 1500) {
  let text = String(value ?? '').replace(/\s+/g, ' ').trim();
  if (text.length > max) text = `${text.slice(0, max)}…`;
  return text.split(/(`[^`]+`)/).map((part, index) => (index % 2 ? part : escapeText(part))).join('');
}

function escapeText(text) {
  return text.replace(/`/g, "'")
    .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    .replace(/([\\[\]!#])/g, '\\$1')
    .replace(/@/g, '＠')
    .replace(/:\/\//g, ':\u200b//')
    .replace(/www\./gi, (match) => `${match.slice(0, 3)}\u200b.`);
}

// Paths missing from the base copy are dropped, so the line never names a file that does not exist.
function rulesLine(rulesRead, ruleFiles, docExists) {
  const read = rulesRead.filter(docExists);
  if (read.length) return `**읽은 규칙** ${read.map((file) => codeSpan(file)).join(', ')}`;
  if (ruleFiles.length) return `**읽은 규칙** ⚠️ 규칙 파일 ${ruleFiles.length}개를 읽지 않음, 규칙 확인 안 함`;
  return '**읽은 규칙** 없음 (기준 브랜치에 규칙 파일 없음)';
}

function totalLine(findings, score) {
  const counts = Object.entries({ blocking: '막음', suggestion: '제안', minor: '사소' })
    .map(([severity, label]) => [label, findings.filter((finding) => finding.severity === severity).length])
    .filter(([, count]) => count).map(([label, count]) => ` · ${label} ${count}`);
  return `## ${TOTALS[verdictOf(findings, score)]}${counts.join('')}`;
}

function titleOf(finding) {
  return `${finding.rule_file === 'none' ? '' : `[${finding.rule_file}] `}${safeText(finding.title, 200)}`;
}

function sizeOf({ added, deleted }) {
  return `+${added} −${deleted}줄`;
}

// Signals come from the findings and the score, so a row's signal and its reason cannot disagree.
function scoreTable(review, attention, location, hasRules) {
  const rows = Object.entries(ROWS).map(([key, name]) => {
    const raised = review.findings.filter((finding) => finding.row === key && MARKS[finding.severity]);
    const worst = raised.find((finding) => finding.severity === 'blocking') || raised[0];
    if (worst) {
      const more = raised.length > 1 ? ` 외 ${raised.length - 1}건` : '';
      return [name, MARKS[worst.severity], `${titleOf(worst)} (${location(worst)})${more}`];
    }
    if (key === 'checklist' && !hasRules) return [name, '➖', '읽을 규칙 파일 없음'];
    return [name, '🟢', safeText(review.row_reasons[key])];
  });
  const { impact, reason, evidence } = review.attention;
  rows.push(['주의도', `${attention.score >= 4 ? '🟠' : '🟢'} ${attention.score}/5`,
    `영향 ${impact}: ${safeText(reason)}${evidence.trim() ? ` (${codeSpan(evidence)})` : ''}`
      + ` · 파일 ${attention.files}개, ${sizeOf(attention)}`]);
  return ['| 항목 | 신호 | 이유 |', '|---|---|---|',
    ...rows.map((cells) => `| ${cells.map((cell) => cell.replace(/\|/g, '\\|')).join(' | ')} |`)];
}

function humanCheck({ impact, area, reason, evidence, check }, attention) {
  const [what, look] = impact >= 4
    ? [`${AREAS[area]}: ${safeText(reason)} (${codeSpan(evidence)})`, safeText(check)]
    : [`변경이 큼 (${sizeOf(attention)}, 파일 ${attention.files}개)`, '큰 변경이라 사람이 한 번 훑어보기'];
  return [`- [ ] **주의도 ${attention.score}/5** · ${what}`, `  볼 것: ${look}`];
}

function todoList(review, attention, location) {
  const order = Object.keys(ROWS);
  const todo = review.findings.filter((finding) => MARKS[finding.severity])
    .sort((a, b) => (b.severity === 'blocking') - (a.severity === 'blocking') || order.indexOf(a.row) - order.indexOf(b.row));
  const human = attention.score >= 4;
  const lines = ['### 끝내려면', '',
    `${todo.length ? `작성자 할 일 ${todo.length}건` : '작성자 할 일 없음: 코드상 완료'}${human ? ' · 사람 확인 1건' : ''}`];
  if (todo.length || human) lines.push('');
  for (const finding of todo) {
    lines.push(`- [ ] ${MARKS[finding.severity]} **${ROWS[finding.row]}** · ${location(finding)} · ${titleOf(finding)}`);
    if (finding.detail.trim()) lines.push(`  ${safeText(finding.detail)}`);
    if (finding.failure_scenario.trim()) lines.push(`  실패: ${safeText(finding.failure_scenario)}`);
  }
  if (human) lines.push(...humanCheck(review.attention, attention));
  return lines;
}

function minorList(findings, location) {
  const minor = findings.filter((finding) => finding.severity === 'minor');
  if (!minor.length) return [];
  return ['', `### 사소 ${minor.length}건 (선택)`, '',
    ...minor.map((finding) => `- ${location(finding)} · ${titleOf(finding)}`)];
}

function renderComment({ pr, range, review, changed, model, effort, contract, pathExists, ruleFiles, docExists }) {
  const attention = attentionOf(review.attention.impact, changed);
  const blobBase = pr.url.replace(/\/pull\/\d+$/, `/blob/${range.to}/`);
  const location = (finding) => {
    const label = codeSpan(`${finding.path}:${finding.line}`);
    if (!pathExists(finding.path)) return label;
    return `[${label}](${blobBase}${finding.path.split('/').map(encodeURIComponent).join('/')}#L${finding.line})`;
  };
  const lines = [
    `<!-- review-pr from=${range.from} to=${range.to} contract=${contract} -->`,
    totalLine(review.findings, attention.score),
    '',
    safeText(review.summary),
    '',
    ...scoreTable(review, attention, location, ruleFiles.length > 0),
    '',
    ...todoList(review, attention, location),
    ...minorList(review.findings, location),
  ];
  if (review.steering.length) {
    lines.push('', `### ⚠️ 리뷰어에게 건 지시 ${review.steering.length}건 (따르지 않음)`, '',
      ...review.steering.map((item) => `- ${safeText(item.where, 200)}: ${codeSpan(item.quote)}`));
  }
  lines.push('', rulesLine(review.rules_read, ruleFiles, docExists), '',
    `<sub>review-pr · 검토 범위 ${range.from.slice(0, 7)}..${range.to.slice(0, 7)} · ${model} (${effort})</sub>`);
  return lines.join('\n');
}

module.exports = { renderComment };
