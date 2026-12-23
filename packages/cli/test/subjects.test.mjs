import assert from 'node:assert/strict'
import test from 'node:test'

import { lintFile } from '@faircopy/core'
import * as builtIn from '@faircopy/rules-default'
import * as nlp from '@faircopy/rules-nlp'

const adapter = {
  name: 'fixture',
  extensions: ['.txt'],
  extract: (_filePath, source) => [{ text: source, sourceMap: Array.from(source, (_, index) => index) }],
}
const rules = [...builtIn.ruleRegistry.values(), ...nlp.ruleRegistry.values()]
  .map(rule => ({ rule, severity: 'warn', options: {} }))
const idsAt = async (source, phrase) => (await lintFile('a.txt', source, [adapter], rules))
  .filter(({ range }) => source.slice(range.start, range.end).includes(phrase))
  .map(({ ruleId }) => ruleId)

test('text that several rules catch for the same reason is reported once', async () => {
  assert.deepEqual(await idsAt('It actually works.', 'actually'), ['no-weasel-words'])
  assert.deepEqual(await idsAt('Add hosts to the whitelist.', 'whitelist'), ['no-non-inclusive-language'])
})

test('text that is wrong for two reasons is reported for both', async () => {
  const found = await idsAt('Changes can make pages slow.', 'can make')
  assert.deepEqual(found.sort(), ['no-weak-modals', 'no-weak-verbs'])
})
