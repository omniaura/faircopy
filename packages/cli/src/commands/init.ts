import { access, readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { CONFIG_FILENAMES, resolveFiles } from '@faircopy/core'

interface Source {
  extensions: string[]
  adapter: string
}

const SOURCES: Source[] = [
  { adapter: 'astro', extensions: ['astro'] },
  { adapter: 'react', extensions: ['tsx', 'jsx'] },
  { adapter: 'markdown', extensions: ['md', 'markdown'] },
  { adapter: 'templ', extensions: ['templ'] },
  { adapter: 'html', extensions: ['html', 'htm'] },
]

const IGNORED = ['**/node_modules/**', '**/*.{test,spec,stories}.*', '**/CHANGELOG.md']

/** `faircopy init`: write a config that fits the files that are here. */
export async function runInit(): Promise<void> {
  const cwd = process.cwd()
  for (const name of CONFIG_FILENAMES) {
    if (await exists(path.join(cwd, name))) {
      process.stderr.write(`error: ${name} is already here\n`)
      process.exit(2)
      return
    }
  }

  const found = await findSources(cwd)
  if (found.length === 0) {
    process.stderr.write(
      `error: no ${SOURCES.flatMap(source => source.extensions).map(ext => `.${ext}`).join(', ')} files here to check\n`,
    )
    process.exit(2)
    return
  }

  const name = await exists(path.join(cwd, 'tsconfig.json')) ? 'faircopy.config.ts' : 'faircopy.config.mjs'
  await writeFile(path.join(cwd, name), configText(found))
  const count = found.reduce((sum, source) => sum + source.count, 0)
  process.stdout.write(`Wrote ${name}, which covers ${count} file${count === 1 ? '' : 's'}.\n`)

  const missing = await missingPackages(cwd, ['faircopy', '@faircopy/config', ...found.map(({ adapter }) => `@faircopy/${adapter}`)])
  const steps = [
    ...(missing.length > 0 ? [`${await installCommand(cwd)} ${missing.join(' ')}`] : []),
    'npx faircopy lint',
    'npx faircopy rules',
  ]
  process.stdout.write(`\nNext:\n${steps.map(step => `  ${step}\n`).join('')}`)
}

async function findSources(cwd: string): Promise<Array<{ adapter: string; globs: string[]; count: number }>> {
  const found: Array<{ adapter: string; globs: string[]; count: number }> = []
  for (const { adapter, extensions } of SOURCES) {
    // Rendered HTML usually repeats copy that another adapter already reads.
    if (adapter === 'html' && found.length > 0) continue
    const suffix = extensions.length > 1 ? `{${extensions.join(',')}}` : extensions[0]!
    const files = await resolveFiles({ files: [`**/*.${suffix}`], ignore: IGNORED, rules: {} }, cwd)
    if (files.length === 0) continue

    const used = extensions.filter(extension => files.some(file => file.endsWith(`.${extension}`)))
    const pattern = used.length > 1 ? `*.{${used.join(',')}}` : `*.${used[0]}`
    const folders = new Set(files.map(file => path.relative(cwd, file).split(path.sep)).map(parts => parts.length > 1 ? parts[0]! : ''))
    found.push({
      adapter: adapter === 'react' && await usesSolid(cwd) ? 'solid' : adapter,
      globs: [...folders].sort().map(folder => folder === '' ? pattern : `${folder}/**/${pattern}`),
      count: files.length,
    })
  }
  return found
}

function configText(found: Array<{ adapter: string; globs: string[] }>): string {
  const adapters = found.map(({ adapter }) => adapter)
  const quoted = (globs: string[]): string => globs.map(glob => `    '${glob.replace(/['\\]/g, '\\$&')}',\n`).join('')
  return `import { defineConfig } from '@faircopy/config'
${adapters.map(name => `import { ${name} } from '@faircopy/${name}'\n`).join('')}
export default defineConfig({
  files: [
${quoted(found.flatMap(({ globs }) => globs))}  ],
  ignore: [
${quoted(IGNORED.slice(1))}  ],
  adapters: [${adapters.map(name => `${name}()`).join(', ')}],
  rules: {
    // Every built-in rule warns. A rule named on its own wins over \`*\`.
    '*': 'warn',
    'no-em-dash': 'error',
    'no-weasel-words': 'error',
    'no-rhetorical-scaffolding': 'error',
  },
  // 29 more rules that read grammar, such as noun strings and vague claims:
  // rulesets: ['@faircopy/rules-nlp'],
})
`
}

async function usesSolid(cwd: string): Promise<boolean> {
  try {
    const manifest = JSON.parse(await readFile(path.join(cwd, 'package.json'), 'utf8')) as Record<string, Record<string, string> | undefined>
    return ['dependencies', 'devDependencies', 'peerDependencies'].some(field => manifest[field]?.['solid-js'] !== undefined)
  } catch {
    return false
  }
}

async function missingPackages(cwd: string, names: string[]): Promise<string[]> {
  const missing: string[] = []
  for (const name of names) {
    let folder = cwd
    let installed = false
    for (;;) {
      installed = await exists(path.join(folder, 'node_modules', name, 'package.json'))
      const parent = path.dirname(folder)
      if (installed || parent === folder) break
      folder = parent
    }
    if (!installed) missing.push(name)
  }
  return missing
}

async function installCommand(cwd: string): Promise<string> {
  const lockfiles: Array<[string, string]> = [
    ['pnpm-lock.yaml', 'pnpm add -D'],
    ['yarn.lock', 'yarn add -D'],
    ['bun.lock', 'bun add -d'],
    ['bun.lockb', 'bun add -d'],
  ]
  for (const [lockfile, command] of lockfiles) {
    if (await exists(path.join(cwd, lockfile))) return command
  }
  return 'npm install -D'
}

async function exists(file: string): Promise<boolean> {
  try {
    await access(file)
    return true
  } catch {
    return false
  }
}
