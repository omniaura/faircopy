import assert from 'node:assert/strict'
import test from 'node:test'

import { createLineIndex, offsetToLineCol } from '../dist/index.js'

test('a line index agrees with a scan from the top at every offset', () => {
  for (const source of ['', 'one line', '\n', 'a\nbb\n\nccc', 'crlf\r\nnext\r\n', '😀\nafter']) {
    const lines = createLineIndex(source)
    for (let offset = 0; offset <= source.length + 1; offset++) {
      assert.deepEqual(lines.at(offset), offsetToLineCol(source, offset), `${JSON.stringify(source)} at ${offset}`)
    }
  }
})
