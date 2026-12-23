# @faircopy/react

React/Vite adapter for [faircopy](https://github.com/omniaura/faircopy). Extracts prose from `.tsx` and `.jsx` files so faircopy can lint it for writing quality issues.

## Install

```sh
pnpm add -D @faircopy/react
```

## Usage

```ts
// faircopy.config.ts
import { defineConfig } from '@faircopy/config'
import { react } from '@faircopy/react'

export default defineConfig({
  adapters: [
    react({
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

## What gets skipped

- Subtrees inside `<script>`, `<style>`, `<code>`, `<pre>`, `<kbd>` tags
- Any element with a `data-faircopy-ignore` attribute
- Whitespace-only text nodes
- Templates with `${}`, function arguments, and other strings in code
