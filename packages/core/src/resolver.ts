import path from 'node:path'
import { globby } from 'globby'
import picomatch from 'picomatch'
import type { FaircopyConfig } from './types.js'

export async function resolveFiles(
  config: FaircopyConfig,
  cwd: string = process.cwd()
): Promise<string[]> {
  const files = await globby(config.files, {
    cwd,
    ignore: config.ignore ?? [],
    gitignore: !config.noGitignore,
    absolute: true,
    onlyFiles: true,
  })
  return files.sort()
}

/** Whether a file is one the globs would select, without reading the disk. */
export function matchesGlobs(filePath: string, globs: string[], cwd: string): boolean {
  const relative = path.relative(cwd, filePath).split(path.sep).join('/')
  if (relative === '' || relative.startsWith('../') || path.isAbsolute(relative)) return false

  const matches = (glob: string): boolean => {
    const pattern = glob.replace(/^\.\//, '').replace(/\/$/, '')
    // A folder's name stands for everything in it, as it does in `files`.
    return picomatch.isMatch(relative, [pattern, `${pattern}/**`])
  }
  const excluded = globs.filter(glob => glob.startsWith('!')).map(glob => glob.slice(1))
  return globs.some(glob => !glob.startsWith('!') && matches(glob)) && !excluded.some(matches)
}
