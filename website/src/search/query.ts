import MiniSearch from 'minisearch';
import { stemmer } from 'stemmer';

interface Section {
  id: string;
  heading: string;
  text: string;
}

interface Page {
  url: string;
  title: string;
  sections: Section[];
}

const word = /[\p{L}\p{N}_]+/gu;
const tokenize = (text: string) => text.match(word) ?? [];
const normalize = (term: string) => stemmer(term.toLowerCase());

// Search whole pages so different sections can satisfy a multi-word query.
export function createSearch(pages: Page[]) {
  const index = new MiniSearch({
    fields: ['title', 'headings', 'body'],
    tokenize,
    processTerm: normalize,
    // Give repeated matches in long reference pages enough weight relative to short guides.
    searchOptions: { bm25: { k: 5, b: 0.4, d: 0 }, boost: { title: 5, headings: 2 }, combineWith: 'AND', prefix: true },
  });
  index.addAll(
    pages.map(({ title, sections, url }, id) => {
      if (!/^\/optipod\/(?:docs\/(?:[\w-]+\/)*|readme\/)$/.test(url)) throw new Error('Unexpected documentation URL');
      // Match both OptimizationPolicy and the two words in its name.
      const names = tokenize(title).filter((t) => /[a-z][A-Z]/.test(t));
      return {
        id,
        title: [title, ...names.map((t) => t.replace(/([a-z])([A-Z])/g, '$1 $2'))].join(' '),
        headings: sections.map((s) => s.heading).join(' '),
        body: sections.map((s) => s.text).join(' '),
      };
    })
  );

  // Use the same stems as the index for ranking excerpts and highlighting.
  const sectionsByPage = pages.map((page) =>
    page.sections.map((part) => ({
      part,
      title: tokenize(part.heading).map(normalize),
      body: tokenize(part.text).map(normalize),
    }))
  );

  return (query: string) => {
    const phrase = /^"(.+)"$/.exec(query.trim())?.[1]?.toLowerCase();
    return index.search(query).flatMap(({ id, terms }) => {
      const page = pages[id];
      const matched = new Set(terms);
      const hits = sectionsByPage[id]
        .map(({ part, title, body }) => {
          const inTitle = title.filter((t) => matched.has(t));
          const inBody = body.filter((t) => matched.has(t));
          // Reward distinct matches and headings, but cap repetition in code examples.
          const score =
            new Set([...inTitle, ...inBody]).size + 4 * Math.min(4, inTitle.length) + 2 * Math.min(8, inBody.length);
          return { part, score };
        })
        .filter(({ part, score }) =>
          phrase ? (part.heading + ' ' + part.text).toLowerCase().includes(phrase) : score > 0
        )
        .sort((a, b) => b.score - a.score)
        .map(({ part }) => part);
      if (phrase && !hits.length && !page.title.toLowerCase().includes(phrase)) return [];
      return [{ page, terms, hits }];
    });
  };
}

// Only insert text nodes and marks, including for matches in code samples.
export function highlight(text: string, terms: string[], excerpt = false) {
  const tokens: RegExpMatchArray[] = [];
  let start = 0;
  let end = text.length;
  for (const match of text.matchAll(word)) {
    if (match.index! >= end) break;
    if (!terms.includes(normalize(match[0]))) continue;
    if (excerpt && !tokens.length) {
      start = Math.max(0, match.index! - 55);
      end = Math.min(text.length, start + 180);
    }
    tokens.push(match);
  }
  if (excerpt && !tokens.length) end = Math.min(end, 180);
  const fragment = document.createDocumentFragment();
  let offset = start;
  if (start) fragment.append('…');
  for (const match of tokens) {
    const i = match.index!;
    if (i < start || i >= end) continue;
    const mark = document.createElement('mark');
    mark.textContent = match[0];
    fragment.append(text.slice(offset, i), mark);
    offset = i + match[0].length;
  }
  fragment.append(text.slice(offset, end));
  if (end < text.length) fragment.append('…');
  return fragment;
}
