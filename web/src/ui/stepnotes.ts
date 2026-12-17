// Readers' notes on steps, and keeping them on the right step when the
// recipe is edited. A note is stored under its step's key ("#id" for a step
// with an id, else its position "section.item") with a snapshot of the
// step's source text. When the step at that key no longer has that text, the
// note goes to the step most like the snapshot; failing that, it's kept
// aside (under a "?" key) for the reader to move or delete.
import { stepKey } from "../runtime/render";
import type { Compiled, Template } from "../runtime/types";

export interface StepNote {
  text: string;
  src?: string; // the step's source text when the note was last placed
  lang?: string; // the page language src is in
}

export interface StepRef {
  k: string;
  src: string;
}

/** Whether a key holds a note whose step couldn't be found. */
export const isLost = (k: string) => k.startsWith("?");

/** Every step in the recipe, shown or not, with its key and source text. */
export function stepRefs(c: Compiled): StepRef[] {
  return c.steps.flatMap((s, si) => s.items.map((st, ii) => ({ k: stepKey(st, si, ii), src: stepSource(st.text) })));
}

/** A template's text and references, flattened; the same whatever servings or options. */
export function stepSource(t: Template): string {
  const out: string[] = [];
  const walk = (v: unknown) => {
    if (typeof v === "string") out.push(v);
    else if (typeof v === "number") out.push(String(v));
    else if (Array.isArray(v)) v.forEach(walk);
    else if (v && typeof v === "object") Object.values(v).forEach(walk);
  };
  walk(t);
  return out.join(" ").replace(/\s+/g, " ").trim();
}

/** Stored notes, from this version (objects) or earlier ones (plain text). */
export function parseStepNotes(v: unknown): Record<string, StepNote> {
  if (!v || typeof v !== "object" || Array.isArray(v)) return {};
  const out: Record<string, StepNote> = {};
  for (const [k, n] of Object.entries(v)) {
    if (typeof n === "string") out[k] = { text: n };
    else if (n && typeof n === "object" && typeof (n as StepNote).text === "string") {
      const { text, src, lang } = n as StepNote;
      out[k] = { text, ...(typeof src === "string" ? { src } : {}), ...(typeof lang === "string" ? { lang } : {}) };
    }
  }
  return out;
}

const words = (s: string) => s.toLowerCase().match(/[\p{L}\p{N}]+/gu) ?? [];

/** How alike two texts are, 0–1 (Dice coefficient over their words). */
export function similarity(a: string, b: string): number {
  const wa = words(a);
  const wb = words(b);
  if (!wa.length || !wb.length) return wa.length === wb.length ? 1 : 0;
  const count = new Map<string, number>();
  for (const w of wa) count.set(w, (count.get(w) ?? 0) + 1);
  let common = 0;
  for (const w of wb) {
    const n = count.get(w) ?? 0;
    if (n > 0) {
      common++;
      count.set(w, n - 1);
    }
  }
  return (2 * common) / (wa.length + wb.length);
}

/** How alike a note's snapshot must be to a step to follow it there. */
export const MATCH = 0.5;

/**
 * Puts each note on the step it belongs to now. Notes whose snapshot is in
 * another language stay where they are (their text can't be compared).
 * Returns the notes rekeyed, with snapshots brought up to date.
 */
export function placeNotes(notes: Record<string, StepNote>, steps: StepRef[], lang: string): Record<string, StepNote> {
  const byK = new Map(steps.map((s, i) => [s.k, { ...s, i }]));
  const out: Record<string, StepNote> = {};
  const pending: [string, StepNote][] = [];
  const lost: StepNote[] = [];
  const snap = (n: StepNote, s: StepRef): StepNote => ({ text: n.text, src: s.src, lang });
  for (const [k, n] of Object.entries(notes)) {
    const at = byK.get(k);
    if (isLost(k)) lost.push(n);
    else if (n.src === undefined || (n.lang !== undefined && n.lang !== lang)) {
      // From before snapshots (take one where it is), or in another language.
      if (!at) lost.push(n);
      else out[k] = n.src === undefined ? snap(n, at) : n;
    } else if (at && (k.startsWith("#") || at.src === n.src)) out[k] = snap(n, at);
    else pending.push([k, n]);
  }
  // Best matches first; each step takes one note.
  const pairs: { p: number; s: StepRef; score: number }[] = [];
  for (const [p, [k, n]] of pending.entries()) {
    const from = byK.get(k)?.i;
    for (const [i, s] of steps.entries()) {
      if (out[s.k]) continue;
      const sim = similarity(n.src ?? "", s.src);
      if (sim < MATCH) continue;
      // Nearer its old place breaks ties between alike steps.
      const near = from === undefined ? 0 : 0.01 * (1 - Math.abs(from - i) / steps.length);
      pairs.push({ p, s, score: sim + near });
    }
  }
  pairs.sort((a, b) => b.score - a.score);
  const done = new Set<number>();
  for (const { p, s } of pairs) {
    const note = pending[p]?.[1];
    if (!note || done.has(p) || out[s.k]) continue;
    done.add(p);
    out[s.k] = snap(note, s);
  }
  for (const [p, [, n]] of pending.entries()) if (!done.has(p)) lost.push(n);
  lost.forEach((n, i) => {
    out[`?${i + 1}`] = n;
  });
  return out;
}
