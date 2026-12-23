import assert from 'node:assert/strict'
import test from 'node:test'

import { solid } from '../dist/index.js'

test('reads control flow children and fallbacks, but not control flow props', async () => {
  const source = `export const Panel = props => (
    <Show when={props.ok ? "really" : "actually"} title="truly" fallback={<p>Nothing here yet.</p>}>
      <For each={props.items}>{item => <li title="A row">Every row.</li>}</For>
    </Show>
  )`
  const segments = await solid().extract('Panel.tsx', source)
  assert.deepEqual(segments.map(segment => segment.text), ['Nothing here yet.', 'A row', 'Every row.'])
})
