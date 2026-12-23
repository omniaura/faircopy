import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdtemp, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const cli = fileURLToPath(new URL('../dist/cli.js', import.meta.url))
const COUNT = 8

/** Enough files and text for several threads, and a rule that names its thread. */
async function largeProject(t, adapterCheck = '') {
  const cwd = await mkdtemp(path.join(tmpdir(), 'faircopy-threads-'))
  t.after(() => rm(cwd, { recursive: true, force: true }))
  await writeFile(path.join(cwd, 'faircopy.config.mjs'), `
    import { isMainThread } from 'node:worker_threads'
    console.log('config loaded')
    export default {
      files: ['*.txt'],
      adapters: [{ name: 'text', extensions: ['.txt'], extract: (_, source) => {
        ${adapterCheck}
        return [{ text: source, sourceMap: Array.from(source, (_, index) => index) }]
      } }],
      rulesets: ['./rules.mjs'],
      rules: { 'which-thread': 'warn', 'no-em-dash': 'error' },
    }
  `)
  await writeFile(path.join(cwd, 'rules.mjs'), `
    import { isMainThread } from 'node:worker_threads'
    const rule = { id: 'which-thread', description: '', check() {
      Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 300)
      return [{ ruleId: 'which-thread', severity: 'warn', message: isMainThread ? 'main' : 'worker', range: { start: 0, end: 1 } }]
    } }
    export const ruleRegistry = new Map([[rule.id, rule]])
  `)
  for (let index = 0; index < COUNT; index++) {
    await writeFile(path.join(cwd, `${index}.txt`), `File ${index} \u2014 here. ` + 'Words to read. '.repeat(5_000))
  }
  return (...args) => {
    const result = spawnSync(process.execPath, [cli, 'lint', '--format', 'json', ...args], { cwd, encoding: 'utf8', timeout: 30_000 })
    assert.ifError(result.error)
    const [printed, ...json] = result.stdout.split('\n')
    assert.equal(printed, 'config loaded')
    const found = JSON.parse(json.join('\n'))
    return {
      status: result.status,
      stderr: result.stderr,
      dashes: found.filter(({ ruleId }) => ruleId === 'no-em-dash').map(({ filePath, startColumn }) => [path.basename(filePath), startColumn]),
      threads: new Set(found.filter(({ ruleId }) => ruleId === 'which-thread').map(({ message }) => message)),
    }
  }
}

const everyDash = Array.from({ length: COUNT }, (_, index) => [`${index}.txt`, 8])

test('a large run uses several threads and reports the same in the same order', async t => {
  const lint = await largeProject(t)
  const one = lint('--concurrency', '1')
  const four = lint('--concurrency', '4')
  assert.deepEqual([...one.threads], ['main'])
  assert.deepEqual([...four.threads].sort(), ['main', 'worker'])
  assert.deepEqual(one.dashes, everyDash)
  assert.deepEqual(four.dashes, everyDash)
  assert.equal(four.stderr, one.stderr)
  assert.equal(four.status, 1)
})

test('files that a worker could not finish are done on the main thread', async t => {
  const lint = await largeProject(t, `if (!isMainThread) throw new Error('not here')`)
  const result = lint('--concurrency', '3')
  assert.deepEqual([...result.threads], ['main'])
  assert.deepEqual(result.dashes, everyDash)
})

test('--concurrency has to be a number from 1', async () => {
  for (const value of ['0', 'many']) {
    const result = spawnSync(process.execPath, [cli, 'lint', '--concurrency', value], { encoding: 'utf8' })
    assert.equal(result.status, 2)
    assert.match(result.stderr, /--concurrency needs a number from 1/)
  }
})
