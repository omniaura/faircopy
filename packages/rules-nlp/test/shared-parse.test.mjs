import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import test from 'node:test'

import { ruleRegistry } from '../dist/index.js'

const fixtures = new URL('./fixtures/', import.meta.url)
const passages = [
  ...readdirSync(fixtures).filter(name => name.endsWith('.txt')).map(name => readFileSync(new URL(name, fixtures), 'utf8')),
  'There are three things. Three things were made faster, and it really quickly gets better and better.',
  'In order to win, we might improve the optimization of onboarding. She made plans. This helps teams.',
]

const check = (rule, text) => rule.check({
  text,
  sourceMap: Array.from({ length: text.length }, (_, index) => index),
  filePath: 'fixture.txt',
  options: {},
})

// Rules share one parse of a passage, so a rule that changed the document would
// change what the rules after it see.
test('a rule finds the same things whichever rules read the passage before it', () => {
  const rules = [...ruleRegistry.values()]
  for (const text of passages) {
    // Reading another passage in between gives each rule a fresh parse.
    const alone = new Map(rules.map(rule => {
      check(rule, 'Another passage.')
      return [rule.id, check(rule, text)]
    }))
    for (const order of [rules, rules.toReversed()]) {
      for (const rule of order) assert.deepEqual(check(rule, text), alone.get(rule.id), rule.id)
      for (const rule of order) assert.deepEqual(check(rule, text), alone.get(rule.id), rule.id)
    }
  }
})
