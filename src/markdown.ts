// markdown shows the Markdown of notes: paragraphs, headings, lists, quotes,
// code, bold, italic, strikethrough, and links, which the page opens in the
// browser. It builds elements, so nothing in the notes runs as HTML.

function h(tag: string, ...children: (Node | string)[]) {
  const node = document.createElement(tag);
  node.append(...children);
  return node;
}

const INLINE = /(\*\*[^*\n]+\*\*|~~[^~\n]+~~|`[^`\n]+`|\[[^\]\n]+\]\([^)\s]+\)|https?:\/\/[^\s<>()]+[^\s<>().,;:!?'"]|(?<![\w*])\*[^*\n]+\*(?!\*)|(?<![\w_])_[^_\n]+_(?![\w_]))/;

function inline(text: string): (Node | string)[] {
  return text.split(INLINE).map((part, i) => {
    if (i % 2 === 0) return part;
    if (part.startsWith("**")) return h("strong", ...inline(part.slice(2, -2)));
    if (part.startsWith("~~")) return h("s", ...inline(part.slice(2, -2)));
    if (part.startsWith("`")) return h("code", part.slice(1, -1));
    if (part.startsWith("*") || part.startsWith("_")) return h("em", ...inline(part.slice(1, -1)));
    const [label, href] = part.startsWith("[") ? [part.slice(1, part.indexOf("](")), part.slice(part.indexOf("](") + 2, -1)] : [part, part];
    const a = h("a", label) as HTMLAnchorElement;
    a.href = href;
    return a;
  });
}

export function markdown(text: string): Node[] {
  const out: Node[] = [];
  const lines = text.replace(/\r\n/g, "\n").split("\n");
  for (let i = 0; i < lines.length; ) {
    const line = lines[i]!;
    let m: RegExpExecArray | null;
    if (!line.trim()) {
      i++;
    } else if (line.startsWith("```")) {
      const code: string[] = [];
      for (i++; i < lines.length && !lines[i]!.startsWith("```"); i++) code.push(lines[i]!);
      i++;
      out.push(h("pre", code.join("\n")));
    } else if ((m = /^#{1,6}\s+(.*)$/.exec(line))) {
      out.push(h("h4", ...inline(m[1]!)));
      i++;
    } else if (/^\s*([-*+]|\d+[.)])\s/.test(line)) {
      const ordered = /^\s*\d/.test(line);
      const items: Node[] = [];
      for (; i < lines.length && /^\s*([-*+]|\d+[.)])\s/.test(lines[i]!); i++) {
        const item = lines[i]!.replace(/^\s*([-*+]|\d+[.)])\s+/, "");
        const box = /^\[( |x|X)\]\s?(.*)$/.exec(item);
        items.push(box ? h("li", box[1] === " " ? "☐ " : "☑ ", ...inline(box[2]!)) : h("li", ...inline(item)));
      }
      out.push(h(ordered ? "ol" : "ul", ...items));
    } else if (line.startsWith(">")) {
      const quote: string[] = [];
      for (; i < lines.length && lines[i]!.startsWith(">"); i++) quote.push(lines[i]!.replace(/^>\s?/, ""));
      out.push(h("blockquote", ...markdown(quote.join("\n"))));
    } else {
      const para: (Node | string)[] = [];
      for (; i < lines.length && lines[i]!.trim() && !/^(#{1,6}\s|```|>|\s*([-*+]|\d+[.)])\s)/.test(lines[i]!); i++) {
        if (para.length) para.push(h("br"));
        para.push(...inline(lines[i]!));
      }
      out.push(h("p", ...para));
    }
  }
  return out;
}
