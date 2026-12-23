import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const cli = fileURLToPath(new URL('../dist/cli.js', import.meta.url))
const markdownUrl = new URL('../../markdown/dist/index.js', import.meta.url).href

async function project(t, copy, name = 'a.md') {
  const cwd = await mkdtemp(path.join(tmpdir(), 'faircopy-formats-'))
  t.after(() => rm(cwd, { recursive: true, force: true }))
  await writeFile(path.join(cwd, 'faircopy.config.mjs'), `
    import { markdown } from ${JSON.stringify(markdownUrl)}
    export default {
      files: ['**/*.md'], adapters: [markdown()],
      rules: { 'no-weasel-words': 'error', 'no-em-dash': 'warn' },
    }
  `)
  await mkdir(path.dirname(path.join(cwd, name)), { recursive: true })
  await writeFile(path.join(cwd, name), copy)
  const { GITHUB_WORKSPACE, GITHUB_STEP_SUMMARY, ...clean } = process.env
  const run = (args, env = {}) => {
    const result = spawnSync(process.execPath, [cli, 'lint', '--no-color', ...args], {
      cwd, encoding: 'utf8', timeout: 15_000, env: { ...clean, NO_COLOR: '1', ...env },
    })
    assert.ifError(result.error)
    return result
  }
  return { cwd, run }
}

const COPY = 'One.\n\nIt is — really —\nactually fast.\n'

test('json says which file, line and text each finding is, in reading order', async t => {
  const { cwd, run } = await project(t, COPY)
  const items = JSON.parse(run(['--format', 'json']).stdout)
  assert.deepEqual(items.map(item => [item.ruleId, item.startLine, item.startColumn, item.endColumn, item.snippet]), [
    ['no-em-dash', 3, 7, 7, '—'],
    ['no-weasel-words', 3, 9, 14, 'really'],
    ['no-em-dash', 3, 16, 16, '—'],
    ['no-weasel-words', 4, 1, 8, 'actually'],
  ])
  assert.ok(items.every(item => path.basename(item.filePath) === 'a.md' && path.isAbsolute(item.filePath)))
  assert.deepEqual(items[0].range, { start: 12, end: 13 })
  assert.ok(cwd)
})

test('pretty puts the marks under the text', async t => {
  const { run } = await project(t, `${'\n'.repeat(120)}> It is — fast.\n`)
  const lines = run([]).stdout.split('\n')
  const source = lines.findIndex(line => line.includes('It is — fast'))
  assert.equal(lines[source + 1].indexOf('^'), lines[source].indexOf('—'))
  assert.equal(lines[source + 1].indexOf('│'), lines[source].indexOf('│'))
})

test('github names files from the checkout and escapes what it prints', async t => {
  const { cwd, run } = await project(t, COPY, 'docs/a, b.md')
  const { stdout } = run(['--format', 'github'], { GITHUB_WORKSPACE: '' })
  assert.match(stdout, /^::warning file=docs\/a%2C b\.md,line=3,endLine=3,col=7,endColumn=8,title=no-em-dash::use a/)
  const nested = run(['--format', 'github'], { GITHUB_WORKSPACE: path.dirname(cwd) })
  assert.match(nested.stdout, new RegExp(`file=${path.basename(cwd)}/docs/a%2C b\\.md`))
})

test('github lists every finding on the summary page', async t => {
  const { cwd, run } = await project(t, 'Really | *fast*.\n\n'.repeat(30))
  const summary = path.join(cwd, 'summary.md')
  await writeFile(summary, 'before\n')
  run(['--format', 'github'], {
    GITHUB_STEP_SUMMARY: summary, GITHUB_SERVER_URL: 'https://github.example', GITHUB_REPOSITORY: 'o/r', GITHUB_SHA: 'abc',
  })
  const text = await readFile(summary, 'utf8')
  assert.match(text, /^before\n/)
  assert.match(text, /30 errors and 0 warnings in 1 file/)
  assert.equal(text.match(/\| error \| Really \|/g).length, 30)
  assert.match(text, /\[59\]\(https:\/\/github\.example\/o\/r\/blob\/abc\/a\.md#L59\)/)
})

test('a summary page that cannot be written does not fail the run', async t => {
  const { cwd, run } = await project(t, 'It is fast.\n')
  const result = run(['--format', 'github'], { GITHUB_STEP_SUMMARY: path.join(cwd, 'missing', 'summary.md') })
  assert.equal(result.status, 0)
  assert.match(result.stderr, /warn: could not write the step summary: ENOENT/)
})

test('sarif names each rule once and points each result at its rule', async t => {
  const { run } = await project(t, COPY, 'docs/a b.md')
  const log = JSON.parse(run(['--format', 'sarif']).stdout)
  assert.equal(log.version, '2.1.0')
  const [{ tool, results, columnKind }] = log.runs
  assert.equal(columnKind, 'utf16CodeUnits')
  assert.deepEqual(tool.driver.rules.map(rule => rule.id), ['no-weasel-words', 'no-em-dash'])
  assert.ok(tool.driver.rules.every(rule => rule.shortDescription.text && rule.help.text))
  assert.equal(results.length, 4)
  for (const result of results) assert.equal(tool.driver.rules[result.ruleIndex].id, result.ruleId)
  assert.equal(results[1].level, 'error')
  assert.deepEqual(results[1].locations[0].physicalLocation, {
    artifactLocation: { uri: 'docs/a%20b.md', uriBaseId: '%SRCROOT%' },
    region: { startLine: 3, startColumn: 9, endLine: 3, endColumn: 15, snippet: { text: 'really' } },
  })
})

test('a mistyped format or warning limit stops the run', async t => {
  const { run } = await project(t, COPY)
  const format = run(['--format', 'jsn'])
  assert.equal(format.status, 2)
  assert.match(format.stderr, /unknown format "jsn"; use one of pretty, json/)
  const limit = run(['--max-warnings', 'none'])
  assert.equal(limit.status, 2)
  assert.match(limit.stderr, /--max-warnings needs a number, not "none"/)
})
