import assert from 'node:assert/strict'
import test from 'node:test'
import { lintFile } from '../../core/dist/index.js'
import { ruleRegistry as defaultRules } from '../../rules-default/dist/index.js'
import { ruleRegistry } from '../dist/index.js'

const adapter = {
  name: 'fixture',
  extensions: ['.txt'],
  async extract(_filePath, source) {
    return [{ text: source, sourceMap: Array.from({ length: source.length }, (_, index) => index) }]
  },
}

/** What the rule flags in the text, as a project would see it. */
async function flagged(rule, text) {
  const found = await lintFile('a.txt', text, [adapter], [{ rule, severity: 'warn', options: {} }])
  return found.map(({ range }) => text.slice(range.start, range.end))
}

const CASES = {
  'no-superlative-claims': {
    fine: ['Back to the top', 'Pin to top.', 'Jump to the top\nSee details.', 'By OWASP Top 10', 'Best practices', 'Do your best.', 'Strip the leading zeros.', 'It sits on top of the stack.'],
    flagged: { 'The best app': ['best'], 'A top agency': ['top'], 'Our leading platform': ['leading'], 'The best best practices': ['best'] },
  },
  'no-vague-quantifiers': {
    fine: ['How many at once', 'Too many browsers are open.', 'A multiple-choice question'],
    flagged: { 'Many teams use it.': ['Many'], 'It has several modes.': ['several'] },
  },
  'no-hedge-words': {
    fine: ['Kind of finding', 'What kind of note?', 'Skip it rather than guess.', 'I would rather wait.'],
    flagged: { 'It is kind of slow.': ['kind of'], 'It is rather slow.': ['rather'] },
  },
  'no-vague-comparatives': {
    fine: ['Learn more', 'Show less', 'More', 'more rows not shown', 'Show 3 more', '10 or more', 'It is not here any more.', 'More details', 'Use lower-case letters.'],
    flagged: { 'It is faster.': ['faster'], 'More power for teams': ['More'], 'A more useful app': ['more useful'], '“It is better.”': ['better'] },
  },
  'no-noun-strings': {
    fine: ['Everyone’s review loops', 'Coding agents (none)', 'Suggests · comments · links', 'Workflow inputs (JSON)', 'Use the sign-in page.', 'Tests cost nothing today.'],
    flagged: { 'The customer data pipeline is slow.': ['customer data pipeline'] },
  },
  'no-stacked-adjectives': {
    fine: ['A user-friendly app', 'Suggested next steps', 'Checked against past jobs', 'The first open seat'],
    flagged: { 'A powerful, intuitive app': ['powerful, intuitive app'] },
  },
  'no-nominalized-phrases': {
    fine: ['Sections of this page', 'The cities of Spain', 'The version of record'],
    flagged: { 'The creation of value': ['creation of value'] },
  },
  'sentence-complexity': {
    fine: ['It may have been removed and it can’t be undone.', 'The page was quickly approved.'],
    flagged: { 'We wrote it, they tested it, she shipped it and you liked it.': ['We wrote it, they tested it, she shipped it and you liked it.'] },
  },
}

for (const [id, { fine, flagged: bad }] of Object.entries(CASES)) {
  test(`${id} leaves everyday phrases alone`, async () => {
    for (const text of fine) assert.deepEqual(await flagged(ruleRegistry.get(id), text), [], text)
    for (const [text, expected] of Object.entries(bad)) {
      assert.deepEqual(await flagged(ruleRegistry.get(id), text), expected, text)
    }
  })
}

const DEFAULT_CASES = {
  'no-filler-words': {
    fine: ['It failed just now.', 'Do it just once.', 'Fast, not just cheap.', 'Save a copy just in case.'],
    flagged: { 'Just try it.': ['Just'] },
  },
  'no-em-dash': {
    fine: ['—'],
    flagged: { 'Fast — and cheap': ['—'], ' — ': ['—'] },
  },
  'no-passive-voice': {
    fine: ['It is read-only here.', 'We are a team based in Oslo.', 'They are in the shared folder.', 'It is as you left it.'],
    flagged: {
      'It was quickly removed.': ['was quickly removed'],
      'It was approved and then it was sent.': ['was approved', 'was sent'],
      'It is to be removed.': ['be removed'],
    },
  },
}

for (const [id, { fine, flagged: bad }] of Object.entries(DEFAULT_CASES)) {
  test(`${id} leaves everyday phrases alone`, async () => {
    for (const text of fine) assert.deepEqual(await flagged(defaultRules.get(id), text), [], text)
    for (const [text, expected] of Object.entries(bad)) {
      assert.deepEqual(await flagged(defaultRules.get(id), text), expected, text)
    }
  })
}
