// Loaded only by subprocess regression tests. No real network or publishing.
import childProcess from 'node:child_process'
import { appendFileSync, readFileSync, writeFileSync } from 'node:fs'
import { syncBuiltinESMExports } from 'node:module'
import { join } from 'node:path'

const scenario = JSON.parse(process.env.FAIRCOPY_RELEASE_TEST_SCENARIO)
const trace = event => appendFileSync(process.env.FAIRCOPY_RELEASE_TEST_TRACE, JSON.stringify(event) + '\n')
globalThis.fetch = async (input, options = {}) => {
  const url = new URL(input)
  const name = decodeURIComponent(url.pathname.replace('/-/npm/v1/oidc/token/exchange/package/', '').replace(/^\//, '').replace(/\/\d+\.\d+\.\d+$/, ''))
  trace({ kind: 'fetch', origin: url.origin, name, method: options.method ?? 'GET' })
  if (url.origin === 'https://oidc.example') {
    if (url.searchParams.get('audience') !== 'npm:registry.npmjs.org') throw new Error('Wrong OIDC audience')
    return Response.json({ value: 'fake-id-token-must-not-be-logged' })
  }
  if (url.origin !== 'https://registry.npmjs.org') throw new Error('Unexpected network destination')
  if (options.method === 'HEAD') return new Response(null, { status: scenario.newPackage === name ? 404 : 200 })
  if (options.method === 'POST') {
    if (options.headers.Authorization !== 'Bearer fake-id-token-must-not-be-logged') throw new Error('Wrong token')
    return scenario.denied === name
      ? Response.json({ error: 'OIDC token exchange error - package not found' }, { status: 404 })
      : Response.json({ token: 'fake-publish-token-must-not-be-logged' })
  }
  throw new Error('Unexpected registry request')
}
childProcess.execFileSync = (command, args, options) => {
  const [action, json, ignoreScripts, destinationFlag, destination] = args
  if (command !== 'npm' || args.length !== 5 || action !== 'pack' || json !== '--json'
    || ignoreScripts !== '--ignore-scripts' || destinationFlag !== '--pack-destination') throw new Error('Unexpected command')
  const manifest = JSON.parse(readFileSync(join(options.cwd, 'package.json'), 'utf8'))
  trace({ kind: 'pack', name: manifest.name, manifest })
  if (scenario.packFailure === manifest.name) throw new Error('npm pack failed')
  const filename = `${manifest.name.replace('@', '').replace('/', '-')}-${manifest.version}.tgz`
  writeFileSync(join(destination, filename), '')
  return JSON.stringify([{ filename }])
}
syncBuiltinESMExports()
