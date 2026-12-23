import { existsSync } from 'node:fs'
import { readFile, stat } from 'node:fs/promises'
import { availableParallelism } from 'node:os'
import { fileURLToPath } from 'node:url'
import { Worker } from 'node:worker_threads'
import { lintFileWithCoverage } from '@faircopy/core'
import type { Adapter, Diagnostic, FileCoverage } from '@faircopy/core'
import type { Project } from './project.js'

export interface FileResult {
  filePath: string
  diagnostics: Diagnostic[]
  source: string
  coverage: FileCoverage
}

export interface Linter {
  adapters: Adapter[]
  project: Project
}

/** What a worker needs to do the same work as the main thread. */
export interface WorkerInput {
  configPath: string
  filePaths: string[]
  /** Indexes into `filePaths`, in the order to take them. */
  order: number[]
  /** One Int32: the position in `order` that nobody has taken yet. */
  next: SharedArrayBuffer
}

export interface WorkerMessage {
  index: number
  result: FileResult
}

/**
 * A thread has to load the config and the rules again and starts out slow, so
 * each one needs this much source to be worth it.
 */
const BYTES_PER_THREAD = 100_000
const MOST_THREADS = 8

export function defaultConcurrency(): number {
  return Math.min(availableParallelism(), MOST_THREADS)
}

/** Lint every file, on several threads when there is enough to read. */
export async function lintFiles(
  filePaths: string[],
  linter: Linter,
  configPath: string,
  concurrency = defaultConcurrency(),
): Promise<FileResult[]> {
  const sizes = await Promise.all(filePaths.map(async filePath => (await stat(filePath)).size))
  const bytes = sizes.reduce((sum, size) => sum + size, 0)
  const threads = Math.min(concurrency, filePaths.length, Math.ceil(bytes / BYTES_PER_THREAD))
  const input: WorkerInput = {
    configPath,
    filePaths,
    // The longest first, so that no thread is left alone with one at the end.
    order: filePaths.map((_, index) => index).sort((a, b) => sizes[b]! - sizes[a]!),
    next: new SharedArrayBuffer(Int32Array.BYTES_PER_ELEMENT),
  }

  const results: Array<FileResult | undefined> = new Array(filePaths.length).fill(undefined)
  const workers: Promise<void>[] = []
  for (let count = 1; count < threads; count++) workers.push(startWorker(input, results))
  await takeFiles(input, async (filePath, index) => { results[index] = await lintOne(filePath, linter) })
  await Promise.all(workers)

  // A file that a worker took and couldn't finish is done here, so that a real
  // error is reported the same way with one thread as with many.
  for (const [index, filePath] of filePaths.entries()) results[index] ??= await lintOne(filePath, linter)
  return results as FileResult[]
}

/** Take files one at a time until none are left, whoever else is taking them. */
export async function takeFiles(
  { filePaths, order, next }: WorkerInput,
  lint: (filePath: string, index: number) => Promise<void>,
): Promise<void> {
  const counter = new Int32Array(next)
  for (;;) {
    const index = order[Atomics.add(counter, 0, 1)]
    if (index === undefined) return
    await lint(filePaths[index]!, index)
  }
}

export async function lintOne(filePath: string, { adapters, project }: Linter): Promise<FileResult> {
  const source = await readFile(filePath, 'utf-8')
  const linted = await lintFileWithCoverage(filePath, source, adapters, project.rulesFor(filePath))
  return { filePath, source, ...linted }
}

/** Resolves when the worker is done, also when it fails. */
function startWorker(input: WorkerInput, results: Array<FileResult | undefined>): Promise<void> {
  const file = fileURLToPath(new URL('./lint-worker.js', import.meta.url))
  if (!existsSync(file)) return Promise.resolve()
  return new Promise(resolve => {
    // What a config prints as it loads was already printed by the main thread.
    const worker = new Worker(file, { workerData: input, stdout: true, stderr: true })
    worker.stdout.resume()
    worker.stderr.resume()
    worker.on('message', ({ index, result }: WorkerMessage) => { results[index] = result })
    worker.on('error', () => resolve())
    worker.on('exit', () => resolve())
  })
}
