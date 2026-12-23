import { cac } from 'cac'
import { runExplain, runRules } from './commands/explain.js'
import { runInit } from './commands/init.js'
import { runLint } from './commands/lint.js'
import { runHookStop } from './commands/hook-stop.js'
import { FORMATS } from './reporters/index.js'
import { didYouMean } from './similar.js'
import { version } from './version.js'

const cli = cac('faircopy')

cli
  .command('lint [...files]', 'Lint files or configured globs')
  .option('-c, --config <path>', 'Explicit config file path')
  .option('--format <name>', `Output format: ${FORMATS.join(' | ')}`, { default: 'pretty' })
  .option('--quiet', 'Suppress warnings; only errors')
  .option('--max-warnings <n>', 'Exit 1 if warnings exceed n')
  .option('--concurrency <n>', 'Threads to use when there is a lot to read')
  .option('--no-color', 'Disable ANSI colors')
  .action(runLint)

cli
  .command('init', 'Write a config that fits this project')
  .action(runInit)

cli
  .command('rules', 'List every rule and how this project sets it')
  .option('-c, --config <path>', 'Explicit config file path')
  .option('--json', 'Print the list as JSON')
  .action(runRules)

cli
  .command('explain <rule>', 'Say what a rule wants and list its options')
  .option('-c, --config <path>', 'Explicit config file path')
  .action(runExplain)

cli
  .command('hook-stop', 'Claude Code Stop hook — blocks the turn if lint errors are found')
  .action(runHookStop)

// No command, or one that doesn't exist, used to print nothing.
cli
  .command('[...args]', 'Show this help')
  .action((args: string[]) => {
    if (args.length === 0) {
      cli.outputHelp()
      return
    }
    const names = cli.commands.map(command => command.name).filter(Boolean)
    process.stderr.write(`error: unknown command "${args[0]}"${didYouMean(args[0]!, names)}\nRun \`faircopy --help\` to list them.\n`)
    process.exit(2)
  })

cli.version(version)
cli.help()

try {
  cli.parse(process.argv, { run: false })
  await cli.runMatchedCommand()
} catch (error) {
  // A mistyped flag is the caller's to fix, so say so without a stack trace.
  if ((error as Error).name !== 'CACError') throw error
  process.stderr.write(`error: ${(error as Error).message}\n`)
  process.exit(2)
}
