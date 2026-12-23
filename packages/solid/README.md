# @faircopy/solid

SolidJS adapter for [faircopy](https://github.com/omniaura/faircopy). Extracts prose from `.tsx` and `.jsx` files so faircopy can lint it for writing quality issues.

## Install

```sh
pnpm add -D @faircopy/solid
```

## Usage

```ts
// faircopy.config.ts
import { defineConfig } from '@faircopy/config'
import { solid } from '@faircopy/solid'

export default defineConfig({
  adapters: [
    solid({
      lintExpressionStrings: true,   // lint { 'string literals' } in JSX (default: true)
      lintProseProps: true,           // lint prose-named attributes like alt, label (default: true)
      // lintProseProps: { props: ['label', 'placeholder'] }, // custom prop list
    }),
  ],
})
```

## What gets extracted

- **JSXText nodes** — visible text content between tags, including elements inside conditions, `.map()` callbacks, and props such as `footer={<p>…</p>}`
- **JSX expression strings** when `lintExpressionStrings` is true: `{'like this'}`, both sides of `{ok ? 'Save' : 'Saved'}`, and fallbacks such as `{name || 'No name yet'}`
- **Prose attribute values** for `label`, `placeholder`, `alt`, `title`, `aria-label`, `aria-description`, `tooltip`, `description` when `lintProseProps` is true, written as a string or as an expression like the ones above

## SolidJS control-flow components

Attributes on `<Show>`, `<For>`, `<Switch>`, `<Match>`, `<Dynamic>`, `<Portal>`, and `<ErrorBoundary>` are skipped because their props (`when`, `each`, `component`, etc.) are code expressions. Their children, and any JSX in a prop such as `fallback`, are still extracted.

## What gets skipped

- Subtrees inside `<script>`, `<style>`, `<code>`, `<pre>`, `<kbd>` tags
- Any element with a `data-faircopy-ignore` attribute
- Whitespace-only text nodes
- Templates with `${}`, function arguments, and other strings in code
