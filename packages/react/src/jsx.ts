// The JSX reader behind @faircopy/react and @faircopy/solid, which bundles it.
import { parse } from '@babel/parser'
import * as t from '@babel/types'
import type { Adapter, ExtractedText } from '@faircopy/core'

export interface JsxAdapterOptions {
  /** Lint string literals in JSX expression containers { 'like this' }. Default true. */
  lintExpressionStrings?: boolean
  /** Lint prose-named JSX attribute string values. Default true. */
  lintProseProps?: boolean | { props: string[] }
  /** Tags whose subtrees should be skipped entirely. */
  skipTags?: string[]
}

export interface JsxDialect {
  name: string
  /** Components whose own props are code, such as Solid's `<Show>`. */
  codePropComponents?: ReadonlySet<string>
}

const DEFAULT_PROSE_PROPS = [
  'label',
  'placeholder',
  'alt',
  'title',
  'aria-label',
  'aria-description',
  'tooltip',
  'description',
]

const DEFAULT_SKIP_TAGS = ['script', 'style', 'code', 'pre', 'kbd']

interface Walk {
  source: string
  extractions: ExtractedText[]
  lintExpressionStrings: boolean
  proseProps: ReadonlySet<string>
  skipTags: ReadonlySet<string>
  codePropComponents: ReadonlySet<string>
}

export function createJsxAdapter(dialect: JsxDialect, options: JsxAdapterOptions): Adapter {
  // JavaScript callers may pass null for the default.
  const lintProseProps = options.lintProseProps ?? true
  const settings = {
    lintExpressionStrings: options.lintExpressionStrings ?? true,
    proseProps: new Set(
      lintProseProps === false ? [] : lintProseProps === true ? DEFAULT_PROSE_PROPS : lintProseProps.props,
    ),
    skipTags: new Set([...DEFAULT_SKIP_TAGS, ...(options.skipTags ?? [])]),
    codePropComponents: dialect.codePropComponents ?? new Set<string>(),
  }

  return {
    name: dialect.name,
    extensions: ['.tsx', '.jsx'],

    async extract(_filePath, source): Promise<ExtractedText[]> {
      let ast: t.File
      try {
        ast = parse(source, { sourceType: 'module', plugins: ['jsx', 'typescript'] })
      } catch {
        return []
      }
      const walk: Walk = { ...settings, source, extractions: [] }
      walkCode(ast.program, walk)
      return walk.extractions
    },
  }
}

/** Find the JSX anywhere in some code. */
function walkCode(node: t.Node, walk: Walk): void {
  if (t.isJSXElement(node)) return walkElement(node, walk)
  if (t.isJSXFragment(node)) return walkChildren(node.children, walk)

  for (const value of Object.values(node)) {
    if (Array.isArray(value)) {
      for (const child of value) if (isNode(child)) walkCode(child, walk)
    } else if (isNode(value)) {
      walkCode(value, walk)
    }
  }
}

function walkElement(node: t.JSXElement, walk: Walk): void {
  const { name, attributes } = node.openingElement
  // A member expression such as <Foo.Bar> is a component, never a DOM tag.
  const tagName = t.isJSXIdentifier(name) ? name.name : null
  const ignored = attributes.some(attr => t.isJSXAttribute(attr) && getAttrName(attr) === 'data-faircopy-ignore')
  if (ignored || (tagName !== null && walk.skipTags.has(tagName.toLowerCase()))) return

  const propsAreCode = tagName !== null && walk.codePropComponents.has(tagName)
  for (const attr of attributes) {
    if (!t.isJSXAttribute(attr) || !attr.value) continue
    const prop = getAttrName(attr)
    const isProse = !propsAreCode && walk.proseProps.has(prop)
    const meta = { type: 'jsx-attr', prop }
    if (t.isStringLiteral(attr.value)) {
      if (isProse) pushText(attr.value, decodeMarkup, meta, walk)
    } else if (t.isJSXExpressionContainer(attr.value)) {
      if (isProse) walkShown(attr.value.expression, meta, walk)
      else walkCode(attr.value.expression, walk)
    } else {
      walkCode(attr.value, walk)
    }
  }

  walkChildren(node.children, walk)
}

function walkChildren(children: t.JSXElement['children'], walk: Walk): void {
  for (const child of children) {
    if (t.isJSXText(child)) {
      pushText(child, decodeMarkup, { type: 'jsx-text' }, walk)
    } else if (t.isJSXExpressionContainer(child)) {
      if (walk.lintExpressionStrings) walkShown(child.expression, { type: 'jsx-expression-string' }, walk)
      else walkCode(child.expression, walk)
    } else {
      walkCode(child, walk)
    }
  }
}

/**
 * Read an expression whose value is shown on the page: a string, either side
 * of a condition, a fallback, and any JSX inside it. A template with `${}` is
 * left out, because its text isn't known here.
 */
function walkShown(node: t.Node, meta: Record<string, unknown>, walk: Walk): void {
  if (t.isStringLiteral(node)) {
    pushText(node, decodeString, meta, walk)
  } else if (t.isTemplateLiteral(node) && node.expressions.length === 0) {
    const [quasi] = node.quasis
    if (quasi) pushText({ start: node.start, end: node.end, value: quasi.value.cooked ?? '' }, decodeString, meta, walk)
  } else if (t.isConditionalExpression(node)) {
    walkCode(node.test, walk)
    walkShown(node.consequent, meta, walk)
    walkShown(node.alternate, meta, walk)
  } else if (t.isLogicalExpression(node)) {
    // The left of `&&` is a condition. The left of `||` and `??` is shown.
    if (node.operator === '&&') walkCode(node.left, walk)
    else walkShown(node.left, meta, walk)
    walkShown(node.right, meta, walk)
  } else {
    walkCode(node, walk)
  }
}

interface Literal {
  start?: number | null
  end?: number | null
  value: string
}

/** Yields how many source units, then how many value units, each token takes. */
type Decode = (raw: string, value: string) => Iterable<[source: number, value: number]>

function pushText(node: Literal, decode: Decode, meta: Record<string, unknown>, walk: Walk): void {
  const text = node.value
  if (!text.trim() || typeof node.start !== 'number' || typeof node.end !== 'number') return

  // JSX text has no quotes around it.
  const quote = decode === decodeString || meta['type'] === 'jsx-attr' ? 1 : 0
  const start = node.start + quote
  const sourceMap: number[] = []
  let offset = start
  for (const [taken, given] of decode(walk.source.slice(start, node.end - quote), text)) {
    // A token copied as it stands maps unit by unit. A decoded one points every
    // unit at the token's start.
    for (let unit = 0; unit < given; unit++) sourceMap.push(offset + (taken === given ? unit : 0))
    offset += taken
  }
  walk.extractions.push({ text, sourceMap, meta })
}

/** Text and attribute strings: character references, and a line break as `\n`. */
function* decodeMarkup(raw: string, value: string): ReturnType<Decode> {
  let at = 0
  for (const [token] of raw.matchAll(/&(?:#x[\da-f]+|#\d+|[a-z][a-z\d]*);|\r\n|[\s\S]/gi)) {
    // A name that isn't a character reference stays as written.
    const isAmpersand = /^&(?:amp|#0*38|#x0*26);$/i.test(token)
    const length = token.length > 1 && (isAmpersand || !value.startsWith(token, at))
      ? String.fromCodePoint(value.codePointAt(at) ?? 0).length
      : token.length
    yield [token.length, length]
    at += length
  }
}

/** JavaScript strings and templates: escapes, and a line continuation as nothing. */
function* decodeString(raw: string, value: string): ReturnType<Decode> {
  let at = 0
  for (const [token] of raw.matchAll(/\\(?:u\{[\da-f]+\}|u[\da-f]{4}|x[\da-f]{2}|[0-7]{1,3}|\r\n|[\s\S])|\r\n|[\s\S]/gi)) {
    const length = /^\\[\r\n\u2028\u2029]/.test(token)
      ? 0
      : token.startsWith('\\u{') ? String.fromCodePoint(value.codePointAt(at) ?? 0).length : 1
    yield [token.length, length]
    at += length
  }
}

function getAttrName(attr: t.JSXAttribute): string {
  return t.isJSXIdentifier(attr.name)
    ? attr.name.name
    : `${attr.name.namespace.name}:${attr.name.name.name}`
}

function isNode(value: unknown): value is t.Node {
  return value !== null && typeof value === 'object' && 'type' in value && typeof value.type === 'string'
}
