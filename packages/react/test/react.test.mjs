import assert from 'node:assert/strict'
import test from 'node:test'

import { react } from '../dist/index.js'

async function read(jsx, options) {
  const source = `export const Page = ({ ok, items, name }) => (\n  <main>\n    ${jsx}\n  </main>\n)\n`
  const segments = await react(options).extract('Page.tsx', source)
  return { source, segments, texts: segments.map(segment => segment.text.trim()) }
}

test('reads elements inside conditions, lists and props', async () => {
  const { texts } = await read(`
    {ok && <p>Shown when ready.</p>}
    {ok ? <p>One side.</p> : <p>The other side.</p>}
    {items.map(item => <li key={item}>Every row. {item.on && <b>Nested deeper.</b>}</li>)}
    <Card footer={<p>In a prop.</p>}>In the card.</Card>`)
  assert.deepEqual(texts, [
    'Shown when ready.', 'One side.', 'The other side.', 'Every row.', 'Nested deeper.', 'In a prop.', 'In the card.',
  ])
})

test('reads strings that a condition or a fallback shows', async () => {
  const { texts } = await read(`
    <button title={ok ? "Save it" : "Nothing to save"}>{ok ? 'Save' : busy ? "Saving" : \`Saved\`}</button>
    <p>{name || "No name yet"}{name ?? 'Unnamed'}{ok && "Ready"}{(ok ? "Yes" : "No")}</p>`)
  assert.deepEqual(texts, [
    'Save it', 'Nothing to save', 'Save', 'Saving', 'Saved', 'No name yet', 'Unnamed', 'Ready', 'Yes', 'No',
  ])
})

test('leaves code alone', async () => {
  const { texts } = await read(`
    {kind === "really" && <Icon name="actually" className={ok ? "truly" : "literally"} />}
    {t("actually.key")}{\`Hello \${name}\`}{log("really") || null}`)
  assert.deepEqual(texts, [])
})

test('skips everything in an ignored element or a skipped tag', async () => {
  const { texts } = await read(`
    <div data-faircopy-ignore title={ok ? "A" : "B"}>{ok && <p>Ignored.</p>}</div>
    <code>{ok ? <b>Code.</b> : "code"}</code>
    <Quote>{ok && <p>Read.</p>}</Quote>`)
  assert.deepEqual(texts, ['Read.'])
  assert.deepEqual((await read('<Quote>{ok && <p>Read.</p>}</Quote>', { skipTags: ['quote'] })).texts, [])
})

test('honours the options for expression strings and props', async () => {
  const jsx = '<p title="Prop" hint="Mine">{ok ? "String" : <b>Element</b>}</p>'
  assert.deepEqual((await read(jsx, { lintExpressionStrings: false })).texts, ['Prop', 'Element'])
  assert.deepEqual((await read(jsx, { lintProseProps: false })).texts, ['String', 'Element'])
  assert.deepEqual((await read(jsx, { lintProseProps: { props: ['hint'] } })).texts, ['Mine', 'String', 'Element'])
})

test('points at the source after an entity or an escape', async () => {
  const { source, segments } = await read(String.raw`<p title="Q&amp;A, really">Don&rsquo;t &amp;amp; &nope; really</p>{'It\'s \u{1F600} \x41 really'}{ok ? "a\
b really" : null}`)
  assert.deepEqual(segments.map(segment => segment.text), [
    'Q&A, really', 'Don’t &amp; &nope; really', 'It\'s 😀 A really', 'ab really',
  ])
  for (const { text, sourceMap } of segments) {
    assert.equal(sourceMap.length, text.length)
    const start = sourceMap[text.lastIndexOf('really')]
    assert.equal(source.slice(start, start + 6), 'really')
  }
})

test('null for lintProseProps means the default', async () => {
  assert.deepEqual((await read('<p title="Prop">Text</p>', { lintProseProps: null })).texts, ['Prop', 'Text'])
})
