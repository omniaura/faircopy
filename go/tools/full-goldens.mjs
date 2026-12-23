// Generates 1:1 parity goldens for EVERY JS Fair Copy package:
//   - all 10 @faircopy/rules-default rules (default + custom options)
//   - all 29 @faircopy/rules-nlp rules (default + custom options)
//   - all 7 adapters (@faircopy/{html,markdown,go,templ,react,solid,astro})
//   - @faircopy/core lintFileWithCoverage, ignore directives, formatAgentCompact, buildAgentJsonPayload
//   - @faircopy/chat parseVoiceProfile + custom voice reviewText
//
// Usage (from repo root, after `pnpm build`):
//   node go/tools/full-goldens.mjs | gzip -9 -n > go/testdata/full-golden.jsonl.gz

import { readFileSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

import {
  lintFileWithCoverage,
  formatAgentCompact,
  buildAgentJsonPayload,
} from '../../packages/core/dist/index.js'
import { ruleRegistry as defaultRules } from '../../packages/rules-default/dist/index.js'
import { ruleRegistry as nlpRules } from '../../packages/rules-nlp/dist/index.js'
import { html } from '../../packages/html/dist/index.js'
import { markdown } from '../../packages/markdown/dist/index.js'
import { go as goAdapter } from '../../packages/go/dist/index.js'
import { templ } from '../../packages/templ/dist/index.js'
import { react } from '../../packages/react/dist/index.js'
import { solid } from '../../packages/solid/dist/index.js'
import { astro } from '../../packages/astro/dist/index.js'
import { reviewText, PRESET_PROFILES } from '../../packages/chat/dist/index.js'
import { parseVoiceProfile } from '../../packages/chat/dist/server.js'

const here = dirname(fileURLToPath(import.meta.url))
const root = resolve(here, '../..')

const read = (rel) => readFileSync(resolve(root, rel), 'utf8')

// Collect rich prose corpus from repo fixtures + targeted rule edge cases.
const corpusTexts = [
  read('packages/rules-nlp/test/fixtures/enterprise-feature.txt'),
  read('packages/rules-nlp/test/fixtures/launch-announcement.txt'),
  read('packages/rules-nlp/test/fixtures/onboarding-email.txt'),
  read('packages/rules-nlp/test/fixtures/saas-hero.txt'),
  read('packages/rules-nlp/test/fixtures/social-ad.txt'),
  // Targeted coverage across all 39 rules:
  'We actually built a world-class, cutting-edge platform — truly seamless and robust. Just try it in order to move the needle.',
  'Great docs are clear, not just cluttered. Without a plan, teams drift. With a plan, teams ship. This distinction matters.',
  'Hey guys, check the whitelist and blacklist on the master slave cluster for a sanity check and blind spot. Master the craft daily.',
  'The release was approved by the team and has been deployed quickly, smoothly, carefully, and reliably to production.',
  'We ship fast. We build tools. We test code. We write docs. The tool works. The team ships. The page loads.',
  'Our very unique, completely finished, totally impossible launch will help you unlock your full potential and take your workflow to the next level.',
  'There are many various different features. I think it seems basically fine in order to leverage synergy and circle back for a deep dive.',
  'Furthermore, it is important to note that we should delve into three things and 5 things to know in today\'s digital age.',
  'The optimization of onboarding and the implementation of authentication require careful planning. Our support team handles customer data storage pipeline configuration issues.',
  'It delivers faster results and makes workflows easier. This enables better outcomes. That brings higher velocity than legacy systems.',
  'We can help and might improve productivity while we make decisions, perform audits, conduct reviews, and carry out plans. She made progress and was conducting tests.',
  'This is a very really quite fast and extremely totally truly reliable engine that runs very really quickly.',
  'Because teams ship daily and engineers write copy while agents generate drafts, although tests pass, if rules are missing or reviews skip prose, unless a gate runs, drift grows.',
  'The comprehensive organizational transformation methodology necessitates systematic operationalization across multidisciplinary stakeholder ecosystems. Furthermore, architectural standardization facilitates infrastructural interoperability throughout heterogeneous enterprise environments. Consequently, longitudinal governance frameworks institutionalize measurable accountability mechanisms across distributed implementation trajectories.',
  '😀 Actually, café owners in São Paulo really — truly — ship fast! In order to win, we must delve into 4 things.',
  'Dr. Smith met at 5 p.m. Today we shipped. Mr. Jones checked e.g. the logs vs. the metrics.',
  '',
  '   ',
]

// Also sample documents from go/testdata/corpus/drafts.txt
for (const doc of read('go/testdata/corpus/drafts.txt').split(/\n---\n/)) {
  if (doc.trim()) corpusTexts.push(doc.trim())
}

const identityMap = (text) => Array.from({ length: text.length }, (_, i) => i)

const serializeDiag = (d) => ({
  ruleId: d.ruleId,
  severity: d.severity,
  message: d.message,
  help: d.help ?? '',
  start: d.range.start,
  end: d.range.end,
  suggest: d.suggest ? {
    description: d.suggest.description,
    edits: (d.suggest.edits ?? []).map(e => ({
      start: e.range.start,
      end: e.range.end,
      replacement: e.replacement,
    })),
  } : null,
})

const out = []

// 1. All 10 default rules (default options)
for (const [id, rule] of defaultRules.entries()) {
  for (const text of corpusTexts) {
    const diags = rule.check({ text, sourceMap: identityMap(text), filePath: 'test.txt', options: {} })
    out.push(JSON.stringify({ kind: 'rule', set: 'default', id, text, options: {}, diagnostics: diags.map(serializeDiag) }))
  }
}

// 2. All 29 NLP rules (default options)
for (const [id, rule] of nlpRules.entries()) {
  for (const text of corpusTexts) {
    const diags = rule.check({ text, sourceMap: identityMap(text), filePath: 'test.txt', options: {} })
    out.push(JSON.stringify({ kind: 'rule', set: 'nlp', id, text, options: {}, diagnostics: diags.map(serializeDiag) }))
  }
}

// 3. Selected custom options checks across default + NLP rules
const customRuleCases = [
  { set: 'default', id: 'no-weasel-words', text: 'Clearly this definitely works.', options: { words: ['clearly', 'definitely'] } },
  { set: 'default', id: 'no-cliches', text: 'A world-class seamless tool.', options: { allow: ['world-class'] } },
  { set: 'default', id: 'no-complex-sentences', text: 'Organizations systematically operationalize multifaceted architectural methodologies across distributed environments.', options: { maxGradeLevel: 8, minWords: 5 } },
  { set: 'default', id: 'no-repetitive-sentence-startings', text: 'We ship fast. We test well. The app runs. The tool works.', options: { threshold: 2, minWords: 2, allow: [] } },
  { set: 'default', id: 'no-rhetorical-scaffolding', text: 'It is fast, not just cheap. Without tests, bugs ship. With tests, they stop. This distinction matters.', options: { allowIsNotConstruction: true } },
  { set: 'nlp', id: 'no-llm-speak', text: 'Furthermore, let us delve into this robust tapestry.', options: { allowedPhrases: ['furthermore', 'robust'] } },
  { set: 'nlp', id: 'no-n-things', text: 'Two things matter. Three things changed. Five items shipped.', options: { minCount: 3, nouns: ['thing', 'things', 'items'] } },
  { set: 'nlp', id: 'no-vague-comparatives', text: 'It runs faster than before and feels better.', options: { requireThan: false } },
  { set: 'nlp', id: 'no-adverb-overuse', text: 'We only quickly and safely ship.', options: { maxAdverbs: 1, allowedAdverbs: ['only'] } },
  { set: 'nlp', id: 'no-noun-strings', text: 'Our customer support team handles user data pipeline issues.', options: { maxConsecutiveNouns: 3, allowedPhrases: ['user data pipeline issues'] } },
  { set: 'nlp', id: 'no-weak-verbs', text: 'We make tools and conduct reviews.', options: { allowList: ['make'] } },
  { set: 'nlp', id: 'sentence-complexity', text: 'We build, test, ship, and monitor code every day.', options: { maxWordCount: 5, maxClauseCount: 2 } },
]
for (const c of customRuleCases) {
  const rule = (c.set === 'default' ? defaultRules : nlpRules).get(c.id)
  const diags = rule.check({ text: c.text, sourceMap: identityMap(c.text), filePath: 'test.txt', options: c.options })
  out.push(JSON.stringify({ kind: 'rule', ...c, diagnostics: diags.map(serializeDiag) }))
}

// 3b. Each rule through the runner, which leaves out everyday and allowed phrases
const passages = [
  'Back to the top. Pin it to top. A top 10 list, a top-left corner, best practices, our best tool, a leading zero and the top\u00a0of the page.',
  'How many are there? Too many. Some items and multiple-choice questions. It costs as\nmany dollars.',
  'Kind of finding. What kind of note? It is kind of slow, rather than fast. I\u2019d rather wait. Pretty-printed, pretty good, rather big.',
  'It failed just now. Do it just once, just in case. Just try it. It is not just fast.',
  'Learn more. Show 3 more rows, 10 or more, more or less. It is faster and more useful. More details here, one more time. Lower-case it.',
  'more rows not shown', 'More', 'More power', '  less noise ahead', '\u2014', '--', ' \u2014 ', 'n/a \u2014 none',
  'It is read-only here. The files are in the shared folder. This is a team based in Oslo. It is as you left it. It was then quickly removed and is set-up. It is to be approved by the end.',
  'Everyone\u2019s review loops \u00b7 cost nothing today. The team\u2019s data pipeline config. Coding agents (none) here. The sign-in page. Customer sign-in page data store.',
  'A user-friendly app. The next big release. Checked against past jobs. A fast, simple, light tool. An open-source, self-hosted, fast app.',
  'It may have been removed and can\u2019t be undone. It has been read, was sent, is gone, and was then quickly lost. "What we knew is what we said and did and saw."',
  'The sections of this page and the cities of the north. The creation of value. Questions of taste. (The deletion of data.)',
  '\u201cIt gets better.\u201d (Better) times \u00b7 worse ones. It\'s been removed. \ud83d\ude00 \u201cFaster!\u201d',
]
const plain = { name: 'plain', extensions: ['.txt'], extract: async (_path, source) => [{ text: source, sourceMap: identityMap(source) }] }
const passageCase = async (set, id, text, options) => {
  const rule = (set === 'default' ? defaultRules : nlpRules).get(id)
  const { diagnostics } = await lintFileWithCoverage('test.txt', text, [plain], [{ rule, severity: 'warn', options }])
  out.push(JSON.stringify({ kind: 'passage', set, id, text, options, diagnostics: diagnostics.map(serializeDiag) }))
}
for (const [set, rules] of [['default', defaultRules], ['nlp', nlpRules]]) {
  for (const id of rules.keys()) {
    for (const text of passages) await passageCase(set, id, text, {})
  }
}
await passageCase('nlp', 'no-hedge-words', 'Rather than wait, go. Quite.', { hedges: ['rather than', 'quite'] })
await passageCase('nlp', 'no-superlative-claims', 'Our Best\n in class tool is the best.', { allowedPhrases: ['best in  class', ' '] })
await passageCase('default', 'no-cliches', 'A seamless (truly seamless) flow.', { allowedPhrases: ['(truly seamless)'] })

// 4. All 7 adapters
const adapterCases = [
  {
    adapter: 'html', filePath: 'post.html', options: {},
    source: '<p>😀 This is <a href="https://really.example">act&#117;ally</a> useful &amp; clear.</p>\r\n<p>really.</p>',
  },
  {
    adapter: 'html', filePath: 'post.htm', options: {},
    source: '<script>actually</script><style>really</style><pre>truly</pre><code>literally</code><template>actually</template><svg><text>really</text></svg><p hidden>actually</p><div aria-hidden="true">really</div><aside data-faircopy-ignore>truly</aside><!-- literally --><p title="really" data-url="https://actually.example">Read <em>actually</em> <a href="https://really.example">the docs</a>.</p><p>https://actually.example</p>',
  },
  {
    adapter: 'html', filePath: 'ephemeris.html', options: {},
    source: read('packages/html/test/fixtures/ephemeris.html'),
  },
  {
    adapter: 'markdown', filePath: 'post.md', options: {},
    source: '# Heading\n\nThis is [**actually** useful](https://really.example "truly"). It might *improve* results.',
  },
  {
    adapter: 'markdown', filePath: 'post.markdown', options: {},
    source: '+++\ntitle = "really"\n+++\n\n> Start\n> actually.\n\n- First\n  really.\n\n| Label | Copy |\n| --- | --- |\n| ~~old~~ | truly |',
  },
  {
    adapter: 'markdown', filePath: 'entities.md', options: {},
    source: '> 😀 \\* act&#117;ally &amp; text\r\n> **really**.',
  },
  {
    adapter: 'markdown', filePath: 'autolink.md', options: {},
    source: '*Actually, contact support@heyditto.ai or www.really.example.*\n\n**Reach us at really@example.com. Actually useful.**',
  },
  {
    adapter: 'markdown', filePath: 'html-in-md.md', options: {},
    source: 'Text <em>actually</em> <code>really</code> <span data-faircopy-ignore>truly</span> end.\n\n<div>Visible <strong>actually</strong><pre>really</pre></div>',
  },
  {
    adapter: 'markdown', filePath: 'ephemeris.md', options: {},
    source: read('packages/markdown/test/fixtures/ephemeris.md'),
  },
  {
    adapter: 'go', filePath: 'sample.go',
    options: { calls: [{ name: 'errs.NewFactory', argumentIndex: 1 }] },
    source: `package sample\n\n// errs.NewFactory(400, "ignore this comment —")\nvar invalid = errs.NewFactory(http.StatusBadRequest, "This is actually invalid — please try again.")\nvar formatted = errs.NewFactory(http.StatusTooManyRequests, fmt.Sprintf("Rate limit reached after %d tries", count))\nvar esc = NewFactory(400, "Use a break \\u2014 please.")\n`,
  },
  {
    adapter: 'templ', filePath: 'email.templ', options: {},
    source: `package emails\n\ntempl Invitation(name string) {\n  @layout("Your invitation is still open", "Review the latest invitation") {\n    <main>\n      <h1>Welcome back</h1>\n      <p>Hello, { name }!</p>\n      <img src="logo.png" alt="The Ditto logo"/>\n      <section data-faircopy-ignore><p>Ignored copy.</p></section>\n    </main>\n  }\n}`,
  },
  {
    adapter: 'react', filePath: 'Hero.tsx', options: {},
    source: `import React from 'react'\nexport function Hero<T extends string>(props: { items: T[] }) {\n  return (\n    <section aria-label="Product overview">\n      <h1>Clean copy before you ship</h1>\n      <p>{'Actually fast workflow'}</p>\n      <code>actually ignored</code>\n      <div data-faircopy-ignore><p>truly ignored</p></div>\n      <input placeholder="Enter your email" />\n    </section>\n  )\n}\n`,
  },
  {
    adapter: 'solid', filePath: 'Panel.tsx', options: {},
    source: `export function Panel(props: { ok: boolean }) {\n  return (\n    <Show when={props.ok} description="ignored control flow prop">\n      <div title="Workspace settings">\n        <p>Welcome back to Ditto.</p>\n        <span>{'Truly local lint'}</span>\n      </div>\n    </Show>\n  )\n}\n`,
  },
  {
    adapter: 'react', filePath: 'Nested.tsx', options: {},
    source: `export const Page = ({ ok, items, name }) => (\n  <main>\n    {ok && <p>Don't stop. Really?</p>} <p>It's {name || "unnamed"}.</p>\n    {ok ? <p>One: yes.</p> : <p>The other? No.</p>}\n    {\n      // Nothing's here: a comment.\n      items.map((item) => <li key={item.id}>Every row. {item.on && <b>Nested {"deeper"}</b>}</li>)}\n    <Card title={ok ? "Save it" : \`Nothing's saved\`} footer={<p title='In "a" prop'>In a prop.</p>}>In the card.</Card>\n    <button aria-label={(name ?? "Unnamed")}>{ok ? 'Save' : name ? "Saving" : \`Hi \${name}\`}</button>\n    {"it's".split(/['"{]/).length > 1 && "Shown"}{name === "x" && <Icon name="code" />}{t("a.key")}{items.map(i => i ? "a" : "b")}\n    <div data-faircopy-ignore title={ok ? "A" : "B"}>{ok && <p>Ignored.</p>}</div><code>{ok ? <b>x</b> : "code"}</code>\n  </main>\n)\n`,
  },
  {
    adapter: 'react', filePath: 'Entities.tsx', options: {},
    source: String.raw`export const Page = () => <p title="Q&amp;A,
over lines">Don&rsquo;t &amp;amp; &nope; &#128512; &#x41; 😀 really{'It\'s \u{1F600} \x41 \u00e9 really'}{ok ? "a\
b really" : null}</p>`,
  },
  {
    adapter: 'react', filePath: 'Comments.tsx', options: {},
    source: `export const Page = () => <div>{ok ? load("a // b") : // it's a note\n  <p>After a note.</p>}{ok && // "one"\n  <p>After another.</p>}{ok ? "http://x" :\n  <p>After a link.</p>}{/^https?:\\/\\//.test(u) ? <p>After a pattern.</p> : null}{ok /* a // b */ && <p>After a block.</p>}{ok /* a\n // b */ && <p>After two lines.</p>}{ok && /* "c" */ // d\n  <p>After both.</p>}</div>`,
  },
  {
    adapter: 'react', filePath: 'Options.tsx', options: { lintExpressionStrings: false, lintProseProps: { props: ['hint'] }, skipTags: ['quote'] },
    source: `export const Page = () => <p title="Prop" hint={ok ? "Mine" : null}>{ok ? "String" : <b>Element</b>}<quote>{ok && <p>Skipped.</p>}</quote></p>`,
  },
  {
    adapter: 'solid', filePath: 'Fallback.tsx', options: {},
    source: `export const Panel = (props) => (\n  <Show when={props.ok ? "really" : "actually"} title="truly" fallback={<p>Nothing here yet.</p>}>\n    <For each={props.items}>{(item) => <li title="A row">Every row.</li>}</For>\n  </Show>\n)\n`,
  },
  {
    adapter: 'astro', filePath: 'bad-copy.astro', options: {},
    source: read('examples/empty-fixture/src/pages/bad-copy.astro'),
  },
  {
    adapter: 'astro', filePath: 'index.astro', options: {},
    source: read('examples/empty-fixture/src/pages/index.astro'),
  },
]

const buildAdapter = (name, opts) => {
  switch (name) {
    case 'html': return html()
    case 'markdown': return markdown()
    case 'go': return goAdapter(opts)
    case 'templ': return templ(opts)
    case 'react': return react(opts)
    case 'solid': return solid(opts)
    case 'astro': return astro(opts)
  }
}

for (const c of adapterCases) {
  const ad = buildAdapter(c.adapter, c.options)
  const segs = await ad.extract(c.filePath, c.source)
  out.push(JSON.stringify({
    kind: 'adapter',
    adapter: c.adapter,
    filePath: c.filePath,
    options: c.options,
    source: c.source,
    segments: segs.map(s => ({ text: s.text, sourceMap: s.sourceMap })),
  }))
}

// 5. Core lintFileWithCoverage + ignore directives + formatAgentCompact + buildAgentJsonPayload
const coreSource = [
  '<!-- faircopy-ignore-next-line no-weasel-words -->',
  'Actually suppressed.',
  '',
  'Actually visible — with an em dash.',
  '',
  'Really bad copy. <!-- faircopy-ignore-line -->',
].join('\n')
const coreRules = [
  { rule: defaultRules.get('no-weasel-words'), severity: 'error', options: {} },
  { rule: defaultRules.get('no-em-dash'), severity: 'warn', options: {} },
]
const coreRes = await lintFileWithCoverage('notes.md', coreSource, [markdown()], coreRules)
const reportInputs = [{ filePath: 'notes.md', diagnostics: coreRes.diagnostics, source: coreSource }]
out.push(JSON.stringify({
  kind: 'core',
  filePath: 'notes.md',
  source: coreSource,
  coverage: coreRes.coverage,
  diagnostics: coreRes.diagnostics.map(serializeDiag),
  agentCompactAll: formatAgentCompact(reportInputs, { includeFile: true, chars: true, snippets: 'all' }),
  agentCompactNone: formatAgentCompact(reportInputs, { includeFile: false, chars: true, snippets: 'none' }),
  agentCompactFirst: formatAgentCompact(reportInputs, { includeFile: true, chars: false, snippets: 'first', snippetChars: 20 }),
  agentJson: buildAgentJsonPayload(reportInputs),
}))

// 6. Voice profile parsing & custom profile reviewText
const voiceDef = {
  version: 1,
  id: 'my-voice',
  rules: {
    'no-em-dash': 'off',
    'chat-no-formal-language': ['warn', { allow: ['kindly send'], phrases: ['custom padding'] }],
  },
}
const vp = parseVoiceProfile(voiceDef)
const profiles = new Map(PRESET_PROFILES)
profiles.set(vp.id, vp)
const voiceTexts = [
  'okay — kindly send that custom padding now',
  'please be advised we shipped — thanks',
]
for (const vt of voiceTexts) {
  out.push(JSON.stringify({
    kind: 'voice',
    profileDef: voiceDef,
    request: JSON.stringify({ version: 1, profile: 'my-voice', text: vt }),
    response: JSON.stringify(reviewText({ version: 1, profile: 'my-voice', text: vt }, profiles)),
  }))
}

process.stdout.write(out.join('\n') + '\n')
