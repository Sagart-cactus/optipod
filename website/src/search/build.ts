import { readdir, readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { AstroIntegration } from 'astro';
import { parse, type DefaultTreeAdapterMap } from 'parse5';

type Element = DefaultTreeAdapterMap['element'];
type Node = DefaultTreeAdapterMap['node'];

const skip = new Set(['script', 'style', 'template', 'noscript', 'svg', 'nav', 'footer', 'button', 'input']);
const blocks = new Set(['p', 'div', 'li', 'pre', 'br', 'hr', 'td', 'th', 'h2', 'h3', 'h4', 'h5', 'h6', 'figcaption']);

function attr(element: Element, name: string) {
  return element.attrs.find((attribute) => attribute.name === name)?.value;
}

function ignored(element: Element) {
  return (
    skip.has(element.tagName) ||
    attr(element, 'hidden') !== undefined ||
    attr(element, 'data-pagefind-ignore') !== undefined ||
    attr(element, 'aria-hidden') === 'true' ||
    /(?:^|\s)(?:sl-anchor-link|sr-only|actions)(?:\s|$)/.test(attr(element, 'class') ?? '')
  );
}

function compact(text: string) {
  return text.replace(/\s+/g, ' ').trim();
}

function headingText(node: Node): string {
  if ('value' in node) return node.value;
  if (!('tagName' in node) || ignored(node)) return '';
  return node.childNodes.map(headingText).join('');
}

function extract(html: string, url: string) {
  let exclude = false;
  let title = '';
  let section = { id: '', heading: '', text: '' };
  const sections = [section];

  function visit(node: Node, inMain: boolean) {
    if ('value' in node && inMain) section.text += node.value;
    if (!('childNodes' in node)) return;
    if ('tagName' in node) {
      if (node.tagName === 'meta') {
        const robots = attr(node, 'name')?.toLowerCase() === 'robots';
        if (
          attr(node, 'http-equiv')?.toLowerCase() === 'refresh' ||
          (robots && /\b(?:noindex|none)\b/i.test(attr(node, 'content') ?? ''))
        ) {
          exclude = true;
        }
        return;
      }
      if (ignored(node)) return;
      if (node.tagName === 'main') inMain = true;
      if (inMain && node.tagName === 'h1') {
        title ||= compact(headingText(node));
        return;
      }
      const id = attr(node, 'id');
      if (inMain && id && /^h[2-6]$/.test(node.tagName)) {
        section = { id, heading: compact(headingText(node)), text: '' };
        sections.push(section);
        return;
      }
    }
    // Expressive Code splits identifiers across inline spans, with a div per line.
    const boundary = inMain && 'tagName' in node && blocks.has(node.tagName);
    if (boundary) section.text += ' ';
    for (const child of node.childNodes) visit(child, inMain);
    if (boundary) section.text += ' ';
  }

  visit(parse(html), false);
  if (exclude || !title) return;
  for (const part of sections) part.text = compact(part.text);
  return { url, title, sections: sections.filter((part) => part.heading || part.text) };
}

async function docsPaths(dir: string, path = 'docs/'): Promise<string[]> {
  const paths: string[] = [];
  for (const entry of await readdir(join(dir, path), { withFileTypes: true })) {
    if (entry.isDirectory()) paths.push(...(await docsPaths(dir, path + entry.name + '/')));
    if (entry.isFile() && entry.name === 'index.html') paths.push(path);
  }
  return paths;
}

export function docsSearch(): AstroIntegration {
  return {
    name: 'optipod-docs-search',
    hooks: {
      'astro:build:done': async ({ dir }) => {
        const root = fileURLToPath(dir);
        const paths = await docsPaths(root);
        // Starlight also renders the documentation collection's README at /readme/.
        if ((await readdir(root)).includes('readme')) paths.push('readme/');
        const pages: NonNullable<ReturnType<typeof extract>>[] = [];
        for (const path of paths.sort()) {
          const html = await readFile(join(root, path, 'index.html'), 'utf8');
          const page = extract(html, '/optipod/' + path);
          if (page) pages.push(page);
        }
        await writeFile(join(root, 'search.json'), JSON.stringify(pages));
      },
    },
  };
}
