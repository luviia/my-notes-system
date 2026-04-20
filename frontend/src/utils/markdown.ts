import MarkdownIt from 'markdown-it'
import markdownItKatex from 'markdown-it-katex'
import hljs from 'highlight.js'

const md = new MarkdownIt({
  html: true,
  linkify: true,
  breaks: true,
  highlight(code: string, language: string) {
    if (language && hljs.getLanguage(language)) {
      const highlighted = hljs.highlight(code, { language, ignoreIllegals: true }).value
      return `<pre class="hljs"><code>${highlighted}</code></pre>`
    }

    const highlighted = hljs.highlightAuto(code).value
    return `<pre class="hljs"><code>${highlighted}</code></pre>`
  },
})

md.use(markdownItKatex)

const defaultRenderToken = md.renderer.renderToken.bind(md.renderer)

md.renderer.renderToken = (tokens, idx, options) => {
  const token = tokens[idx]
  if (token.block && token.nesting === 1 && token.map) {
    token.attrSet('data-source-line', String(token.map[0]))
  }

  return defaultRenderToken(tokens, idx, options)
}

export function renderMarkdown(source: string): string {
  return md.render(source || '')
}
