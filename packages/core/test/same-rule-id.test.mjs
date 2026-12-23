import assert from 'node:assert/strict'
import test from 'node:test'

import { lintFile } from '../dist/index.js'

const adapter = {
  name: 'fixture',
  extensions: ['.txt'],
  async extract(_filePath, source) {
    return [{ text: source, sourceMap: Array.from(source, (_, index) => index) }]
  },
}

/** A configured rule that flags each phrase it is given. */
function flags(ruleId, severity, message, phrases) {
  return {
    severity,
    options: {},
    rule: {
      id: ruleId,
      description: 'fixture rule',
      check({ text }) {
        return phrases.map(phrase => {
          const start = text.indexOf(phrase)
          return { ruleId, severity: 'warn', message, range: { start, end: start + phrase.length } }
        })
      },
    },
  }
}

const SOURCE = 'The page was approved and the plan was sent.'
const lint = async rules =>
  (await lintFile('a.txt', SOURCE, [adapter], rules)).map(({ message, severity }) => `${message}:${severity}`)

test('two packs with the same rule id report overlapping text once', async () => {
  assert.deepEqual(await lint([
    flags('no-passive-voice', 'warn', 'first', ['was approved']),
    flags('no-passive-voice', 'warn', 'second', ['was approved and']),
  ]), ['first:warn'])
})

test('the more severe of the two findings is kept, whichever comes first', async () => {
  const warns = flags('no-passive-voice', 'warn', 'warns', ['was approved'])
  const fails = flags('no-passive-voice', 'error', 'fails', ['was approved'])
  assert.deepEqual(await lint([warns, fails]), ['fails:error'])
  assert.deepEqual(await lint([fails, warns]), ['fails:error'])
})

test('one severe finding replaces every milder one it overlaps', async () => {
  assert.deepEqual(await lint([
    flags('no-passive-voice', 'warn', 'part', ['was approved', 'was sent']),
    flags('no-passive-voice', 'error', 'whole', [SOURCE]),
  ]), ['whole:error'])
})

test('text only one pack catches is still reported', async () => {
  assert.deepEqual(await lint([
    flags('no-passive-voice', 'warn', 'first', ['was approved']),
    flags('no-passive-voice', 'warn', 'second', ['was approved', 'was sent']),
  ]), ['first:warn', 'second:warn'])
})

test('different rules, and one rule on its own, may flag the same text', async () => {
  assert.deepEqual(await lint([
    flags('no-passive-voice', 'warn', 'passive', ['was approved', 'was approved and']),
    flags('no-weak-verbs', 'warn', 'weak', ['was approved']),
  ]), ['passive:warn', 'passive:warn', 'weak:warn'])
})

test('one rule configured under two names reports text once', async () => {
  const rule = flags('no-passive-voice', 'warn', 'passive', ['was approved'])
  assert.deepEqual(await lint([rule, { ...rule, severity: 'error' }]), ['passive:error'])
})

test('rules with the same subject report overlapping text once', async () => {
  const about = (subject, ...args) => {
    const flagged = flags(...args)
    return { ...flagged, rule: { ...flagged.rule, subject } }
  }
  assert.deepEqual(await lint([
    about('filler', 'no-weasel-words', 'warn', 'weasel', ['was approved']),
    about('filler', 'no-hedge-words', 'error', 'hedge', ['approved', 'was sent']),
    about('length', 'sentence-complexity', 'warn', 'long', [SOURCE]),
    flags('no-weak-verbs', 'warn', 'weak', ['approved']),
  ]), ['hedge:error', 'hedge:error', 'long:warn', 'weak:warn'])
})
