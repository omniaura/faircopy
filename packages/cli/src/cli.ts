import { cac } from 'cac'
import { runLint } from './commands/lint.js'
import { runHookStop } from './commands/hook-stop.js'
import { FORMATS } from './reporters/index.js'
import { version } from './version.js'

const cli = cac('faircopy')

cli
  .command('lint [...files]', 'Lint files or configured globs')
  .option('-c, --config <path>', 'Explicit config file path')
  .option('--format <name>', `Output format: ${FORMATS.join(' | ')}`, { default: 'pretty' })
  .option('--quiet', 'Suppress warnings; only errors')
  .option('--max-warnings <n>', 'Exit 1 if warnings exceed n')
  .option('--no-color', 'Disable ANSI colors')
  .action(runLint)

cli
  .command('hook-stop', 'Claude Code Stop hook — blocks the turn if lint errors are found')
  .action(runHookStop)

cli.version(version)
cli.help()

cli.parse()
