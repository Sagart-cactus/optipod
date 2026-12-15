import { strict as assert } from 'node:assert';
import { readFile } from 'node:fs/promises';
import test from 'node:test';
import { createSearch } from '../.astro/search-tests/query.js';

const pages = JSON.parse(await readFile('dist/search.json', 'utf8'));
const search = createSearch(pages);

test('search keeps the installation guide and its OCI section reachable', () => {
  for (const query of ['installation', 'INSTALLATIONS', 'instal']) {
    const [result] = search(query);
    assert.equal(result.page.url, '/optipod/docs/getting-started/installation/');
    assert.ok(result.hits.some((hit) => hit.id === 'install-from-oci-registry'));
  }
});

test('documentation queries return useful destinations and no duplicate pages', () => {
  for (const [query, path] of [
    ['architecture', 'concepts/architecture'],
    ['cpu limits', 'reference/annotations'],
    ['optimization policies', 'reference/crd-spec'],
    ['resource requests', 'concepts/terminology'],
    ['webhook', 'advanced/webhook-config'],
  ]) {
    const urls = search(query).map((result) => result.page.url);
    assert.ok(urls.slice(0, 3).includes('/optipod/docs/' + path + '/'), query);
    assert.equal(new Set(urls).size, urls.length);
  }
  assert.deepEqual(search('qzxvwmnqjyrbkzz'), []);
  assert.deepEqual(search('...'), []);
});

test('multi-word queries can span sections while quotes require a contiguous phrase', () => {
  const page = {
    url: '/optipod/docs/example/',
    title: 'Example',
    sections: [
      { id: 'a', heading: 'CPU', text: 'Tune your workloads' },
      { id: 'b', heading: 'Memory', text: 'Review the limits' },
    ],
  };
  const find = createSearch([page]);
  assert.equal(find('CPU limits').length, 1);
  assert.deepEqual(find('"CPU limits"'), []);
  assert.equal(find('"your workloads"')[0].hits[0].id, 'a');
  assert.throws(() => createSearch([{ ...page, url: 'https://example.org/' }]), /Unexpected/);
});

test('accidentally enabling the disabled Pagefind integration fails visibly', async () => {
  const guard = await import('pagefind');
  assert.throws(() => guard.createIndex(), /Pagefind is disabled/);
  guard.close();
});
