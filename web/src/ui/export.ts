// Mirror of internal/export Markdown(): the browser's "Download Markdown"
// matches `get-cooked export -f md` byte for byte (tested via goldens).
import type { Compiled, IngM, Model, Seg, Value } from "../runtime/types";
import { qtyString } from "../runtime/units";
import { num, t } from "./i18n";

export interface Meta {
  title: string;
  description?: string;
  source?: Source | null;
}

/** A recipe's source; name is already the display label (name, URL or PDF file name). */
export interface Source {
  name?: string;
  url?: string;
  page?: number;
  credit?: string;
}

/** Mirror of export.Credit: the source line, with the name linked by link when it has a URL. */
export function creditLine(src: Source | null | undefined, link: (label: string, url: string) => string): string {
  if (!src?.name) return "";
  let name = src.url ? link(src.name, src.url) : src.name;
  const page = src.page && src.page > 0 ? t("source_page", { n: num(src.page) }) : "";
  let line = src.credit || `${t("source")}: {source}`;
  if (!line.includes("{source}")) line = `${line.replace(/ +$/, "")} {source}`;
  if (!line.includes("{page}") && page) name += `, ${page}`;
  if (!page) line = line.replace(", {page}", "");
  return line.replace("{page}", page).replace("{source}", name);
}

export function summary(c: Compiled, m: Model, opts: Record<string, Value>): string {
  const parts: string[] = [];
  for (const o of c.options ?? []) {
    if (!m.options.includes(o.id)) continue;
    const v = o.id in opts ? opts[o.id] : o.default;
    if (o.type === "toggle") {
      if (v === true) parts.push(o.label);
    } else if (o.type === "choice") {
      if (o.swap && v === o.default) continue; // nothing swapped
      const ch = o.choices?.find((x) => x.id === v);
      if (ch) parts.push(`${o.label}: ${ch.label}`);
    } else {
      parts.push(`${o.label}: ${num(String(Math.round(Number(v) * 100) / 100))}${o.unit ?? ""}`);
    }
  }
  if (m.system !== "original") parts.push(`${t("units")}: ${t(`units_${m.system}`)}`);
  return parts.join(" · ");
}

export function stepText(segs: Seg[]): string {
  return segs.map((s) => (s.t === "ing" && s.q !== "" ? s.q + s.j : "") + s.v).join("");
}

function ingLine(it: IngM): string {
  let s = it.name;
  if (it.q) s = qtyString(it.q) + it.j + s;
  if (it.note) s += `, ${it.note}`;
  return s;
}

function uses(it: IngM): string {
  return it.uses.map((u) => t("uses", { q: u.q, n: num(u.n) })).join(" · ");
}

/** The reader's own notes: on the whole recipe, and on steps by their key. */
export interface ReaderNotes {
  recipe?: string;
  steps?: Record<string, string>;
}

// A reader's note as a quote, each line prefixed by indent.
function quote(indent: string, label: string, text: string): string {
  const lines = text.trim().split(/\r?\n/);
  return `${lines.map((l, i) => `${indent}>${i === 0 ? ` **${label}:** ${l}` : l ? ` ${l}` : ""}`).join("\n")}\n`;
}

export function toMarkdown(
  meta: Meta,
  c: Compiled,
  m: Model,
  opts: Record<string, Value>,
  notes: ReaderNotes = {},
): string {
  let b = `# ${meta.title}\n\n`;
  if (meta.description) b += `${meta.description}\n\n`;
  b += `**${[m.yield, ...m.times.map((x) => `${x.label} ${x.text}`)].join(" · ")}**\n\n`;
  const sum = summary(c, m, opts);
  if (sum) b += `*${sum}*\n\n`;
  for (const n of m.notes) if (n.kind === "warning") b += `> ⚠ ${n.text}\n\n`;
  b += `## ${t("ingredients")}\n\n`;
  for (const s of m.ingredients) {
    if (s.title) b += `### ${s.title}\n\n`;
    for (const it of s.items) {
      const u = uses(it);
      b += `- ${ingLine(it)}${u ? ` (${u})` : ""}\n`;
    }
    b += "\n";
  }
  if (m.equipment.length > 0) {
    b += `## ${t("equipment")}\n\n`;
    for (const e of m.equipment) b += `- ${e.name}${e.note ? `, ${e.note}` : ""}\n`;
    b += "\n";
  }
  b += `## ${t("steps")}\n\n`;
  for (const s of m.steps) {
    if (s.title) b += `### ${s.title}\n\n`;
    for (const st of s.items) {
      b += `${num(st.n)}. ${stepText(st.segs)}\n`;
      if (st.note) b += `   *${st.note}*\n`;
      const mine = notes.steps?.[st.k]?.trim();
      if (mine) b += `\n${quote("   ", t("step_note"), mine)}\n`;
    }
    b += "\n";
  }
  const tips = m.notes.filter((n) => n.kind !== "warning");
  if (tips.length > 0) {
    b += `## ${t("notes")}\n\n`;
    for (const n of tips) b += `- ${n.text}\n`;
    b += "\n";
  }
  const mine = notes.recipe?.trim();
  if (mine) b += `## ${t("my_notes")}\n\n${mine}\n\n`;
  const line = creditLine(meta.source, (label, url) => `[${label}](${url})`);
  if (line) b += `${line}\n`;
  return `${b.replace(/\n+$/, "")}\n`;
}

export function download(name: string, text: string, type = "text/markdown"): void {
  const url = URL.createObjectURL(new Blob([text], { type: `${type};charset=utf-8` }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
