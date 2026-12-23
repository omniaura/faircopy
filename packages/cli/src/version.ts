import { createRequire } from 'node:module'

// Read the version from this package's own manifest at runtime, so it tracks
// the lockstep release version instead of a hard-coded string. Both src/ and
// dist/ sit one level below package.json, which npm always ships.
export const { version } = createRequire(import.meta.url)('../package.json') as { version: string }
