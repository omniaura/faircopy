import type { Adapter } from '@faircopy/core'
import { createJsxAdapter } from './jsx.js'
import type { JsxAdapterOptions } from './jsx.js'

export interface ReactAdapterOptions extends JsxAdapterOptions {}

export function react(options: ReactAdapterOptions = {}): Adapter {
  return createJsxAdapter({ name: '@faircopy/react' }, options)
}
