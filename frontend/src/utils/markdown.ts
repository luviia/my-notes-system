import MarkdownIt from 'markdown-it'
import markdownItKatex from 'markdown-it-katex'
import hljs from 'highlight.js'

function getFenceLanguage(info: string): string {
  return info.trim().split(/\s+/)[0]?.toLowerCase() ?? ''
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function sourceLineAttr(line?: number): string {
  return typeof line === 'number' ? ` data-source-line="${line}"` : ''
}

function highlightCode(code: string, language: string): string {
  if (language && hljs.getLanguage(language)) {
    return hljs.highlight(code, { language, ignoreIllegals: true }).value
  }

  return hljs.highlightAuto(code).value
}

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function shouldSkipHighlight(parent: Element): boolean {
  return Boolean(
    parent.closest(
      'pre, code, script, style, textarea, svg, math, .markdown-mermaid, .katex, .search-highlight',
    ),
  )
}

function shouldOpenInNewTab(href: string): boolean {
  return /^(https?:)?\/\//i.test(href) || /^mailto:/i.test(href) || href.startsWith('/api/assets/')
}

const md = new MarkdownIt({
  html: true,
  linkify: true,
  breaks: true,
})

md.use(markdownItKatex)

md.renderer.rules.fence = (tokens, idx) => {
  const token = tokens[idx]
  const language = getFenceLanguage(token.info)
  const lineAttr = sourceLineAttr(token.map?.[0])

  if (language === 'mermaid') {
    return `<pre class="mermaid markdown-mermaid"${lineAttr}>${escapeHtml(token.content)}</pre>\n`
  }

  return `<pre class="hljs"${lineAttr}><code>${highlightCode(token.content, language)}</code></pre>\n`
}

const defaultRenderToken = md.renderer.renderToken.bind(md.renderer)
const defaultLinkOpen =
  md.renderer.rules.link_open ??
  ((tokens, idx, options, _env, self) => self.renderToken(tokens, idx, options))

md.renderer.rules.link_open = (tokens, idx, options, env, self) => {
  const token = tokens[idx]
  const href = token.attrGet('href') ?? ''

  if (shouldOpenInNewTab(href)) {
    token.attrSet('target', '_blank')
    token.attrSet('rel', 'noopener noreferrer')
  }

  return defaultLinkOpen(tokens, idx, options, env, self)
}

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

export function highlightMarkdownHtml(html: string, keyword: string): string {
  const trimmedKeyword = keyword.trim()
  if (!trimmedKeyword || typeof document === 'undefined') {
    return html
  }

  const template = document.createElement('template')
  template.innerHTML = html

  const pattern = new RegExp(escapeRegExp(trimmedKeyword), 'gi')
  const walker = document.createTreeWalker(template.content, NodeFilter.SHOW_TEXT, {
    acceptNode(node) {
      const parent = node.parentElement
      if (!parent || !node.nodeValue || shouldSkipHighlight(parent)) {
        return NodeFilter.FILTER_REJECT
      }

      pattern.lastIndex = 0
      return pattern.test(node.nodeValue) ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT
    },
  })

  const matchedTextNodes: Text[] = []
  while (walker.nextNode()) {
    matchedTextNodes.push(walker.currentNode as Text)
  }

  matchedTextNodes.forEach((node) => {
    const text = node.nodeValue ?? ''
    const fragment = document.createDocumentFragment()
    let lastIndex = 0

    pattern.lastIndex = 0
    for (const match of text.matchAll(pattern)) {
      const matchText = match[0]
      const matchIndex = match.index ?? 0
      if (matchIndex > lastIndex) {
        fragment.append(document.createTextNode(text.slice(lastIndex, matchIndex)))
      }

      const mark = document.createElement('mark')
      mark.className = 'search-highlight'
      mark.textContent = matchText
      fragment.append(mark)
      lastIndex = matchIndex + matchText.length
    }

    if (lastIndex < text.length) {
      fragment.append(document.createTextNode(text.slice(lastIndex)))
    }

    node.replaceWith(fragment)
  })

  return template.innerHTML
}
