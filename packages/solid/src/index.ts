import type { Adapter } from '@faircopy/core'
import { createJsxAdapter } from '../../react/src/jsx.js'
import type { JsxAdapterOptions } from '../../react/src/jsx.js'

export interface SolidAdapterOptions extends JsxAdapterOptions {}

/**
 * SolidJS control-flow components whose attributes are code expressions,
 * not prose. JSX inside them, such as a `fallback`, is still read.
 */
const SOLID_CONTROL_FLOW: ReadonlySet<string> = new Set([
  'Show',
  'For',
  'Switch',
  'Match',
  'Dynamic',
  'Portal',
  'ErrorBoundary',
])

export function solid(options: SolidAdapterOptions = {}): Adapter {
  return createJsxAdapter({ name: '@faircopy/solid', codePropComponents: SOLID_CONTROL_FLOW }, options)
}
