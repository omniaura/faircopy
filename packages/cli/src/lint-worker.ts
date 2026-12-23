import { parentPort, workerData } from 'node:worker_threads'
import { loadConfigFile } from '@faircopy/core'
import { lintOne, takeFiles } from './lint-files.js'
import type { WorkerInput, WorkerMessage } from './lint-files.js'
import { loadProject } from './project.js'

const input = workerData as WorkerInput
const { config, configPath } = await loadConfigFile(input.configPath)
const linter = { adapters: config.adapters ?? [], project: await loadProject(config, configPath) }

await takeFiles(input, async (filePath, index) => {
  parentPort!.postMessage({ index, result: await lintOne(filePath, linter) } satisfies WorkerMessage)
})
