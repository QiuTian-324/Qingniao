/**
 * 轻量 Markdown 渲染器（AI 回答专用，无第三方依赖）。
 * 覆盖：标题、段落、粗/斜体、删除线、行内代码、代码块（带复制按钮）、
 * 有序/无序列表（支持一层嵌套）、引用、表格、分割线、链接与图片。
 * 所有原始文本先做 HTML 转义，防止模型输出注入脚本。
 */

const ESC: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&#39;'
}

export function escapeHtml(s: string): string {
  return s.replace(/[&<>"']/g, (c) => ESC[c] || c)
}

function safeUrl(url: string): string {
  const u = url.trim()
  if (/^(https?:\/\/|mailto:)/i.test(u) || u.startsWith('/')) {
    return u.replace(/"/g, '%22').replace(/\s/g, '%20')
  }
  return '#'
}

function inline(src: string): string {
  // 先把行内代码抽出来，避免其中的 * _ 被当成强调标记
  const codes: string[] = []
  let text = src.replace(/`([^`\n]+)`/g, (_m, c: string) => {
    codes.push(c)
    return `\u0000${codes.length - 1}\u0000`
  })

  text = escapeHtml(text)

  // 图片（必须在链接之前）
  text = text.replace(/!\[([^\]]*)\]\(([^)\s]+)\)/g, (_m, alt: string, url: string) => {
    return `<img src="${safeUrl(url)}" alt="${alt}" loading="lazy">`
  })
  // 链接
  text = text.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_m, label: string, url: string) => {
    return `<a href="${safeUrl(url)}" target="_blank" rel="noopener noreferrer">${label}</a>`
  })
  // 粗体 / 删除线
  text = text.replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>')
  text = text.replace(/__([^_\n]+)__/g, '<strong>$1</strong>')
  text = text.replace(/~~([^~\n]+)~~/g, '<del>$1</del>')
  // 斜体（仅单星号，避免误伤 snake_case）
  text = text.replace(/(^|[^*])\*([^*\n]+)\*(?!\*)/g, '$1<em>$2</em>')

  // 还原行内代码
  text = text.replace(/\u0000(\d+)\u0000/g, (_m, i: string) => `<code>${escapeHtml(codes[Number(i)] || '')}</code>`)
  return text
}

function isTableSep(line: string): boolean {
  return /^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)+\|?\s*$/.test(line)
}

function splitRow(row: string): string[] {
  return row
    .trim()
    .replace(/^\|/, '')
    .replace(/\|$/, '')
    .split('|')
    .map((c) => c.trim())
}

function parseList(lines: string[], start: number): [string, number] {
  const first = lines[start].match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/)
  if (!first) return ['', start + 1]
  const baseIndent = first[1].length
  const ordered = /\d+\./.test(first[2])
  let html = ordered ? '<ol>' : '<ul>'
  let i = start
  let openLi = false
  while (i < lines.length) {
    const m = lines[i].match(/^(\s*)([-*+]|\d+\.)\s+(.*)$/)
    if (!m) {
      // 列表项的续行（缩进但不带标记）
      if (lines[i].trim() !== '' && /^\s{2,}/.test(lines[i]) && openLi) {
        html = html.replace(/<\/li>$/, ` ${inline(lines[i].trim())}</li>`)
        i++
        continue
      }
      break
    }
    const indent = m[1].length
    if (indent < baseIndent) break
    if (indent > baseIndent) {
      const [sub, next] = parseList(lines, i)
      if (openLi) {
        html = html.replace(/<\/li>$/, `${sub}</li>`)
      } else {
        html += sub
        openLi = true
      }
      i = next
      continue
    }
    // 同级但有序/无序类型切换时结束当前列表，交给外层开新列表
    if (/\d+\./.test(m[2]) !== ordered) break
    html += `<li>${inline(m[3])}</li>`
    openLi = true
    i++
  }
  html += ordered ? '</ol>' : '</ul>'
  return [html, i]
}

export function renderMarkdown(input: string): string {
  if (!input) return ''
  const lines = input.replace(/\r\n?/g, '\n').split('\n')
  const out: string[] = []
  let i = 0

  while (i < lines.length) {
    const line = lines[i]

    // 代码块
    const fence = line.match(/^\s*```(\S*)\s*$/)
    if (fence) {
      const lang = fence[1] || ''
      const buf: string[] = []
      i++
      while (i < lines.length && !/^\s*```\s*$/.test(lines[i])) {
        buf.push(lines[i])
        i++
      }
      if (i < lines.length) i++ // 跳过结束围栏
      const code = buf.join('\n')
      out.push(
        `<pre class="md-pre"><div class="md-pre__bar"><span class="md-pre__lang">${escapeHtml(lang || 'text')}</span>` +
          `<button type="button" class="md-copy">复制</button></div><code>${escapeHtml(code)}</code></pre>`
      )
      continue
    }

    // 标题
    const h = line.match(/^(#{1,6})\s+(.*)$/)
    if (h) {
      const lv = Math.min(h[1].length + 1, 5) // # → h2，避免与页面 h1 冲突
      out.push(`<h${lv}>${inline(h[2].trim())}</h${lv}>`)
      i++
      continue
    }

    // 分割线
    if (/^\s*([-*_])(\s*\1){2,}\s*$/.test(line)) {
      out.push('<hr>')
      i++
      continue
    }

    // 表格
    if (line.includes('|') && i + 1 < lines.length && isTableSep(lines[i + 1])) {
      const head = splitRow(line)
      const aligns = splitRow(lines[i + 1]).map((c) =>
        c.startsWith(':') && c.endsWith(':') ? 'center' : c.endsWith(':') ? 'right' : ''
      )
      i += 2
      const rows: string[][] = []
      while (i < lines.length && lines[i].trim() !== '' && lines[i].includes('|')) {
        rows.push(splitRow(lines[i]))
        i++
      }
      let t = '<div class="md-table-wrap"><table><thead><tr>'
      t += head.map((c, idx) => `<th${aligns[idx] ? ` style="text-align:${aligns[idx]}"` : ''}>${inline(c)}</th>`).join('')
      t += '</tr></thead><tbody>'
      for (const r of rows) {
        t +=
          '<tr>' +
          head.map((_, idx) => `<td${aligns[idx] ? ` style="text-align:${aligns[idx]}"` : ''}>${inline(r[idx] || '')}</td>`).join('') +
          '</tr>'
      }
      t += '</tbody></table></div>'
      out.push(t)
      continue
    }

    // 引用（支持嵌套渲染）
    if (/^\s*>/.test(line)) {
      const buf: string[] = []
      while (i < lines.length && /^\s*>/.test(lines[i])) {
        buf.push(lines[i].replace(/^\s*>\s?/, ''))
        i++
      }
      out.push(`<blockquote>${renderMarkdown(buf.join('\n'))}</blockquote>`)
      continue
    }

    // 列表
    if (/^\s*([-*+]|\d+\.)\s+/.test(line)) {
      const [html, next] = parseList(lines, i)
      out.push(html)
      i = next
      continue
    }

    // 空行
    if (line.trim() === '') {
      i++
      continue
    }

    // 段落：吃到空行或下一个块级结构
    const para: string[] = []
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !/^\s*(```|#{1,6}\s|>|([-*+]|\d+\.)\s)/.test(lines[i]) &&
      !/^\s*([-*_])(\s*\1){2,}\s*$/.test(lines[i]) &&
      !(lines[i].includes('|') && i + 1 < lines.length && isTableSep(lines[i + 1]))
    ) {
      para.push(lines[i])
      i++
    }
    if (para.length === 0) {
      // 兜底，避免死循环
      para.push(lines[i])
      i++
    }
    out.push(`<p>${inline(para.join('\n')).replace(/\n/g, '<br>')}</p>`)
  }

  return out.join('\n')
}
