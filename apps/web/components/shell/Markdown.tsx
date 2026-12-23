import React from "react";

/** Small, dependency-free markdown renderer. Builds React nodes, never raw HTML. */
export function Markdown({ text, onCite }: { text: string; onCite?: (n: number) => void }) {
  return <div className="qs-md">{blocks(text, onCite)}</div>;
}

function blocks(text: string, onCite?: (n: number) => void): React.ReactNode[] {
  const out: React.ReactNode[] = [];
  const lines = text.replace(/\r/g, "").split("\n");
  let i = 0;
  const isItem = (l: string) => /^\s*([-*•]|\d+[.)])\s+/.test(l);
  const isBreak = (l: string) => !l.trim() || /^#{1,6}\s/.test(l) || /^```/.test(l) || isItem(l) || /^>\s?/.test(l) || /^\s*([-*_])\1{2,}\s*$/.test(l);

  while (i < lines.length) {
    const line = lines[i];
    if (!line.trim()) { i++; continue; }

    if (/^```/.test(line)) {
      const code: string[] = [];
      for (i++; i < lines.length && !/^```/.test(lines[i]); i++) code.push(lines[i]);
      i++;
      out.push(<pre key={i}><code>{code.join("\n")}</code></pre>);
    } else if (/^#{1,6}\s/.test(line)) {
      out.push(<h3 key={i}>{inline(line.replace(/^#+\s+/, ""), onCite)}</h3>);
      i++;
    } else if (/^\s*([-*_])\1{2,}\s*$/.test(line)) {
      out.push(<hr key={i} />);
      i++;
    } else if (isItem(line)) {
      const ordered = /^\s*\d/.test(line);
      const items: React.ReactNode[] = [];
      while (i < lines.length && (isItem(lines[i]) || (/^\s{2,}\S/.test(lines[i]) && items.length))) {
        items.push(<li key={i}>{inline(lines[i].replace(/^\s*([-*•]|\d+[.)])\s+/, "").trim(), onCite)}</li>);
        i++;
      }
      out.push(ordered ? <ol key={i}>{items}</ol> : <ul key={i}>{items}</ul>);
    } else if (/^>\s?/.test(line)) {
      const quote: string[] = [];
      for (; i < lines.length && /^>\s?/.test(lines[i]); i++) quote.push(lines[i].replace(/^>\s?/, ""));
      out.push(<blockquote key={i}>{inline(quote.join(" "), onCite)}</blockquote>);
    } else {
      const para = [line];
      for (i++; i < lines.length && !isBreak(lines[i]); i++) para.push(lines[i]);
      out.push(<p key={i}>{inline(para.join(" "), onCite)}</p>);
    }
  }
  return out;
}

const TOKEN = /(\*\*[^*]+\*\*|`[^`]+`|\*[^*\s][^*]*\*|\[[^\]]+\]\(https?:\/\/[^)\s]+\)|\[\d{1,3}\])/g;

function inline(text: string, onCite?: (n: number) => void): React.ReactNode[] {
  return text.split(TOKEN).map((part, i) => {
    const link = /^\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)$/.exec(part);
    const cite = /^\[(\d{1,3})\]$/.exec(part);
    if (link) return <a key={i} href={link[2]} target="_blank" rel="noreferrer">{link[1]}</a>;
    if (cite && onCite) {
      return <button key={i} type="button" className="qs-cite" aria-label={`Source ${cite[1]}`} onClick={() => onCite(Number(cite[1]))}>{cite[1]}</button>;
    }
    if (/^\*\*[^*]+\*\*$/.test(part)) return <strong key={i}>{part.slice(2, -2)}</strong>;
    if (/^`[^`]+`$/.test(part)) return <code key={i}>{part.slice(1, -1)}</code>;
    if (/^\*[^*]+\*$/.test(part)) return <em key={i}>{part.slice(1, -1)}</em>;
    return part;
  });
}
