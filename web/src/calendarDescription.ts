import {LinkifyIt} from 'linkify-it'

const links = new LinkifyIt()
type Segment = {text:string, href?:string}

function destination(value:string) {
  try {
    const url = new URL(value.startsWith('//') ? 'https:' + value : value)
    if (['https:', 'http:', 'mailto:', 'tel:'].includes(url.protocol)) return url.href
  } catch {
    // Invalid links remain readable as text.
  }
}

export function descriptionParts(description:string) {
  const parts:Segment[] = []
  function addText(text:string) {
    let offset = 0
    for (const match of links.match(text) ?? []) {
      if (match.index > offset) parts.push({text:text.slice(offset,match.index)})
      const href = match.schema ? match.url : 'https://' + match.raw
      parts.push({text:match.raw, href:destination(href)})
      offset = match.lastIndex
    }
    if (offset < text.length) parts.push({text:text.slice(offset)})
  }

  // Parse formatting in an inert template. Only text and validated links reach the overlay.
  const template = document.createElement('template')
  template.innerHTML = description.replace(/<(https?:\/\/[^<>\s]+)>/gi, '&lt;$1&gt;')
  function visit(node:Node) {
    if (node.nodeType === Node.TEXT_NODE) {
      addText(node.textContent ?? '')
      return
    }
    if (!(node instanceof Element) || node.matches('script,style,template,iframe,object')) return
    if (node.matches('a[href]')) {
      const href = destination(node.getAttribute('href') ?? '')
      parts.push({text:node.textContent?.trim() || href || '', href})
      return
    }
    if (node.matches('br')) parts.push({text:'\n'})
    for (const child of node.childNodes) visit(child)
    if (node.matches('div,p,li,h1,h2,h3,blockquote')) parts.push({text:'\n'})
  }
  for (const node of template.content.childNodes) visit(node)
  return parts
}
