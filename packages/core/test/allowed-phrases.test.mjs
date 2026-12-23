import assert from 'node:assert/strict'
import test from 'node:test'

import { lintFile } from '../dist/index.js'

const adapter = {
  name: 'fixture',
  extensions: ['.txt'],
  // Source offsets are shifted, so a mix-up with text offsets shows.
  async extract(_filePath, source) {
    return [{ text: source.slice(2), sourceMap: Array.from({ length: source.length - 2 }, (_, index) => index + 2) }]
  },
}

/** Lint with a rule that flags every "best". */
async function flagged(text, { allowedPhrases, everyday } = {}) {
  const rule = {
    id: 'no-best',
    description: 'fixture rule',
    everyday,
    check: ({ text: passage, sourceMap }) => Array.from(passage.matchAll(/best/gi), ({ index }) => ({
      ruleId: 'no-best', severity: 'warn', message: 'best', range: { start: sourceMap[index], end: sourceMap[index + 3] + 1 },
    })),
  }
  const found = await lintFile('a.txt', `> ${text}`, [adapter], [{ rule, severity: 'warn', options: { allowedPhrases } }])
  return found.map(({ range }) => range.start - 2)
}

test('any rule leaves out what sits inside an allowed phrase', async () => {
  assert.deepEqual(await flagged('Best Buy is best.'), [0, 12])
  assert.deepEqual(await flagged('Best Buy is best.', { allowedPhrases: ['best buy'] }), [12])
  assert.deepEqual(await flagged('Our Best\n  Buy card', { allowedPhrases: ['best  buy'] }), [])
})

test('an allowed phrase matches whole words only', async () => {
  assert.deepEqual(await flagged('Best Buyers', { allowedPhrases: ['best buy'] }), [0])
  assert.deepEqual(await flagged('the (best) one', { allowedPhrases: ['(best)'] }), [])
  assert.deepEqual(await flagged('best', { allowedPhrases: ['', '  '] }), [0])
  assert.deepEqual(await flagged('Best cafés, best CAFÉ', { allowedPhrases: ['best café'] }), [0])
  assert.deepEqual(await flagged('best𝖠 𝖠best best', { allowedPhrases: ['best'] }), [0, 9])
  assert.deepEqual(await flagged('préétoile best, étoile best', { allowedPhrases: ['étoile best'] }), [10])
})

test('an everyday phrase excuses a finding shorter than itself', async () => {
  const everyday = /\bbest(?:\s+practices)?\b/gi
  assert.deepEqual(await flagged('Best practices are best.', { everyday }), [19])
})
