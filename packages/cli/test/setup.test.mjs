import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, readFile, realpath, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const cli = fileURLToPath(new URL('../dist/cli.js', import.meta.url))
const markdownUrl = new URL('../../markdown/dist/index.js', import.meta.url).href

async function project(t, files) {
  const cwd = await realpath(await mkdtemp(path.join(tmpdir(), 'faircopy-setup-')))
  t.after(() => rm(cwd, { recursive: true, force: true }))
  for (const [name, text] of Object.entries(files)) {
    await mkdir(path.dirname(path.join(cwd, name)), { recursive: true })
    await writeFile(path.join(cwd, name), text)
  }
  const { GITHUB_WORKSPACE, GITHUB_STEP_SUMMARY, ...env } = process.env
  const run = (args, input = '') => {
    const result = spawnSync(process.execPath, [cli, ...args], {
      cwd, input, encoding: 'utf8', timeout: 15_000, env: { ...env, NO_COLOR: '1' },
    })
    assert.ifError(result.error)
    return result
  }
  return { cwd, run }
}

/** A project whose config has these fields, checked with the Markdown adapter. */
const configured = (t, config, files) => project(t, {
  'faircopy.config.mjs': `
    import { markdown } from ${JSON.stringify(markdownUrl)}
    export default { files: ['**/*.md'], adapters: [markdown()], ...${JSON.stringify(config)} }
  `,
  ...files,
})

/** The rules that found something, by file. */
function found(run) {
  const result = run(['lint', '--format', 'json'])
  const byFile = {}
  for (const { filePath, ruleId, severity } of JSON.parse(result.stdout)) {
    (byFile[path.basename(filePath)] ??= []).push(`${ruleId}:${severity}`)
  }
  return { byFile, stderr: result.stderr }
}

test('init covers the files that are there, and lint runs with the result', async t => {
  const { cwd, run } = await project(t, {
    'docs/guide.md': 'Actually fine.',
    'docs/CHANGELOG.md': 'Skipped.',
    'src/App.tsx': 'export const App = () => <p>Hi</p>',
    'src/App.test.tsx': '',
    'node_modules/x/a.md': '',
    'pnpm-lock.yaml': '',
    'tsconfig.json': '{}',
  })
  const result = run(['init'])
  assert.equal(result.status, 0, result.stderr)
  assert.match(result.stdout, /Wrote faircopy\.config\.ts, which covers 2 files\./)
  assert.match(result.stdout, /pnpm add -D faircopy @faircopy\/config @faircopy\/react @faircopy\/markdown\n/)

  const text = await readFile(path.join(cwd, 'faircopy.config.ts'), 'utf8')
  assert.match(text, /'src\/\*\*\/\*\.tsx'/)
  assert.match(text, /'docs\/\*\*\/\*\.md'/)
  assert.match(text, /adapters: \[react\(\), markdown\(\)\]/)

  const again = run(['init'])
  assert.equal(again.status, 2)
  assert.match(again.stderr, /faircopy\.config\.ts is already here/)
  assert.equal(await readFile(path.join(cwd, 'faircopy.config.ts'), 'utf8'), text)
})

test('init picks the Solid adapter for a Solid project, and writes nothing where there is no copy', async t => {
  const solid = await project(t, { 'App.jsx': '', 'package.json': '{"dependencies":{"solid-js":"1"}}' })
  assert.match(solid.run(['init']).stdout, /npm install -D faircopy @faircopy\/config @faircopy\/solid\n/)
  assert.match(await readFile(path.join(solid.cwd, 'faircopy.config.mjs'), 'utf8'), /files: \[\n    '\*\.jsx',\n  \]/)

  const empty = await project(t, { 'main.rs': '' })
  const result = empty.run(['init'])
  assert.equal(result.status, 2)
  assert.match(result.stderr, /no \.astro, .* files here/)
})

test('* sets every loaded rule, <package>/* one ruleset, and a named rule wins', async t => {
  const copy = { 'a.md': 'It is actually fast — and rather good. In order to win, go.' }
  const all = await configured(t, { rules: { 'no-em-dash': 'error', '*': 'warn', 'no-weasel-words': 'off' } }, copy)
  assert.deepEqual(found(all.run).byFile, { 'a.md': ['no-em-dash:error', 'no-redundant-phrases:warn'] })

  const nlp = await configured(t, { rules: { '@faircopy/rules-nlp/*': 'warn', '*': 'off' } }, copy)
  assert.ok(found(nlp.run).byFile['a.md'].includes('no-hedge-words:warn'))
  assert.ok(!found(nlp.run).byFile['a.md'].includes('no-em-dash:warn'))
})

test('a bare ID that two rulesets share runs both, and reports the text once', async t => {
  const { run } = await configured(t, {
    rulesets: ['@faircopy/rules-nlp'], rules: { 'no-passive-voice': 'warn' },
  }, { 'a.md': 'The page was approved.' })
  const { byFile, stderr } = found(run)
  assert.deepEqual(byFile, { 'a.md': ['no-passive-voice:warn'] })
  assert.doesNotMatch(stderr, /warn:/)
  assert.match(stderr, /rules=2/)
})

test('overrides change the rules for some files, and a bare severity keeps the options', async t => {
  const { run } = await configured(t, {
    rules: { 'no-filler-words': ['warn', { words: ['simply'] }], 'no-em-dash': 'error' },
    overrides: [
      { files: ['docs', '!docs/new'], rules: { '*': 'off' } },
      { files: ['docs/new/**', 'b.md'], rules: { 'no-filler-words': 'error' } },
    ],
  }, { 'a.md': 'Simply — go.', 'b.md': 'Simply — go.', 'docs/c.md': 'Simply — go.', 'docs/new/d.md': 'Simply — go.' })
  assert.deepEqual(found(run).byFile, {
    'a.md': ['no-filler-words:warn', 'no-em-dash:error'],
    'b.md': ['no-filler-words:error', 'no-em-dash:error'],
    'd.md': ['no-filler-words:error', 'no-em-dash:error'],
  })
})

test('a ruleset can be a file in the project', async t => {
  const { run } = await configured(t, { rulesets: ['./copy-rules.mjs'], rules: { 'no-kittens': 'error' } }, {
    'a.md': 'Two kittens.',
    'copy-rules.mjs': `
      const rule = { id: 'no-kittens', description: 'No kittens', check: ({ text, sourceMap }) =>
        [...text.matchAll(/kittens/g)].map(({ index }) => ({ ruleId: 'no-kittens', severity: 'warn', message: 'no kittens',
          range: { start: sourceMap[index], end: sourceMap[index + 6] + 1 } })) }
      export const ruleRegistry = new Map([[rule.id, rule]])
    `,
  })
  assert.deepEqual(found(run).byFile, { 'a.md': ['no-kittens:error'] })
  assert.match(run(['rules']).stdout, /error no-kittens/)
})

test('mistakes in the config are named, with the likely fix', async t => {
  const { run } = await configured(t, {
    rulesets: ['@faircopy/rules-nlp', './missing.mjs', './throws.mjs'],
    rules: {
      'no-jargn': 'warn',
      'no-jargon': ['warn', { phrase: ['x'], phrases: 'leverage' }],
      'no-em-dash': 'warning',
      'no-weasel-words': 'on',
      'no-hedge-words': ['warn', { allowedPhrases: ['rather'] }],
      'no-overused-adverbs': ['warn', { adverbs: ['quickly'] }],
    },
  }, { 'a.md': 'A — b.', 'throws.mjs': `throw 'not today'` })
  const { byFile, stderr } = found(run)
  assert.match(stderr, /warn: unknown rule "no-jargn"; did you mean "no-jargon"\?/)
  assert.match(stderr, /warn: rule "no-jargon" has no option "phrase"; did you mean "phrases"\?/)
  assert.match(stderr, /warn: option "phrases" of rule "no-jargon" should be a list, not a string/)
  assert.match(stderr, /warn: rule "no-em-dash" is set to "warning"; read as "warn"/)
  assert.match(stderr, /warn: rule "no-weasel-words" is set to "on"; use "off", "warn" or "error"/)
  assert.match(stderr, /warn: could not load ruleset "\.\/missing\.mjs": /)
  assert.match(stderr, /warn: could not load ruleset "\.\/throws\.mjs": not today/)
  assert.doesNotMatch(stderr, /allowedPhrases|overused/)
  assert.deepEqual(byFile, { 'a.md': ['no-em-dash:warn'] })
})

test('a wrong option is named and left out, whichever way the rule is set', async t => {
  const { run } = await configured(t, {
    rulesets: ['@faircopy/rules-nlp', './own.mjs'],
    rules: {
      '*': ['off', { allowedPhrases: 'kitten' }],
      'no-kittens': ['error', { allowedPhrases: ['a kitten', 7], anything: 1 }],
      'no-overused-adverbs': ['warn', { adverbs: 'quickly' }],
    },
  }, {
    'a.md': 'It quickly ran, quickly sat, quickly ate and quickly slept, a kitten.',
    'own.mjs': `export const ruleRegistry = new Map([['no-kittens', {
      id: 'no-kittens', description: 'x',
      check: ({ text }) => [{ ruleId: 'no-kittens', message: 'x', range: { start: text.indexOf('kitten'), end: text.indexOf('kitten') + 6 } }],
    }]])`,
  })
  const { byFile, stderr } = found(run)
  assert.match(stderr, /warn: option "allowedPhrases" of rule "\*" should be a list of strings/)
  assert.match(stderr, /warn: option "allowedPhrases" of rule "no-kittens" should be a list of strings/)
  assert.match(stderr, /warn: option "adverbs" of rule "no-overused-adverbs" should be a list, not a string/)
  assert.doesNotMatch(stderr, /anything/)
  assert.deepEqual(byFile, { 'a.md': ['no-overused-adverbs:warn', 'no-kittens:error'] })
})

test('explain shows a rule, its options and its setting', async t => {
  const { run } = await configured(t, { rules: { '*': 'warn' } }, {})
  const set = run(['explain', 'no-weasel-words']).stdout
  assert.match(set, /words: \[actually, truly, really, literally\]/)
  assert.match(set, /In this project\n  warn/)

  const unloaded = run(['explain', '@faircopy/rules-nlp/no-jargon']).stdout
  assert.match(unloaded, /off\. To turn it on:\n\n    rulesets: \['@faircopy\/rules-nlp'\],\n    rules: \{ 'no-jargon': 'warn' \}/)

  const unknown = run(['explain', 'no-jargn'])
  assert.equal(unknown.status, 2)
  assert.match(unknown.stderr, /did you mean "no-jargon"\?/)
})

test('rules lists every rule, with or without a config', async t => {
  const { run } = await project(t, {})
  const rows = JSON.parse(run(['rules', '--json']).stdout)
  assert.equal(rows.length, 39)
  assert.ok(rows.every(row => row.severity === 'off' && row.description))
})

test('an unknown command or flag exits 2 without a stack trace', async t => {
  const { run } = await project(t, {})
  const command = run(['lnt'])
  assert.equal(command.status, 2)
  assert.match(command.stderr, /unknown command "lnt"; did you mean "lint"\?/)
  const flag = run(['lint', '--formt', 'json'])
  assert.equal(flag.status, 2)
  assert.match(flag.stderr, /^error: Unknown option `--formt`\n$/)
  assert.match(run([]).stdout, /Commands:/)
})

test('hook-stop checks only touched files that the config covers', async t => {
  const { cwd, run } = await configured(t, { files: ['docs/**/*.md'], ignore: ['docs/old/**'], rules: { 'no-em-dash': 'error' } }, {
    'docs/a.md': 'A — b.', 'docs/old/b.md': 'A — b.', 'c.md': 'A — b.', 'docs/untouched.md': 'A — b.',
  })
  const stop = async (...names) => {
    const transcript = path.join(cwd, 'transcript.jsonl')
    await writeFile(transcript, names.map(name => JSON.stringify({
      message: { content: [{ type: 'tool_use', name: 'Edit', input: { file_path: path.join(cwd, name) } }] },
    })).join('\n'))
    return run(['hook-stop'], JSON.stringify({ cwd, transcript_path: transcript })).stdout
  }
  assert.equal(await stop('c.md', 'docs/old/b.md'), '')
  const blocked = JSON.parse(await stop('c.md', 'docs/a.md'))
  assert.match(blocked.reason, /found 1 error\./)
  assert.match(blocked.reason, /docs\/a\.md/)
})
