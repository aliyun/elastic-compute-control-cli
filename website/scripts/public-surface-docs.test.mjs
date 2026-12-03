import assert from 'node:assert/strict';
import {readFile, readdir} from 'node:fs/promises';
import path from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const websiteDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const docs = {
  products: 'docs/reference/products.md',
  english: {
    quickStart: 'docs/getting-started/quick-start.md',
    discovery: 'docs/user-guide/discovery.md',
    quickStartHeading: 'List Products',
    discoveryHeading: 'Products',
  },
  chinese: {
    quickStart: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current/getting-started/quick-start.md',
    discovery: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current/user-guide/discovery.md',
    quickStartHeading: '列出产品',
    discoveryHeading: '产品',
  },
};

const coverage = {
  English: {
    page: 'docs/reference/resource-coverage.md',
    resources: 'docs/reference/resources',
    groupingLabel: 'grouping command',
  },
  Chinese: {
    page: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resource-coverage.md',
    resources: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources',
    groupingLabel: '分组命令',
  },
};

async function read(relativePath) {
  return readFile(path.join(websiteDir, relativePath), 'utf8');
}

function section(markdown, heading) {
  const marker = `## ${heading}\n`;
  const start = markdown.indexOf(marker);
  assert.notEqual(start, -1, `missing ${marker.trim()} section`);
  const contentStart = start + marker.length;
  const nextHeading = markdown.indexOf('\n## ', contentStart);
  return markdown.slice(contentStart, nextHeading === -1 ? undefined : nextHeading);
}

function generatedProductIds(markdown) {
  return [...markdown.matchAll(/^## \[([^\]]+)\]\([^\n]+\)$/gm)]
    .map((match) => match[1].toLowerCase());
}

function quickStartProductIds(markdown, heading) {
  return [...section(markdown, heading).matchAll(/^\| `([^`]+)` \|/gm)]
    .map((match) => match[1]);
}

function quickStartPurposeCells(markdown, heading) {
  const cells = new Map();
  for (const line of section(markdown, heading).split('\n')) {
    const row = line.match(/^\| `([^`]+)` \| (.+) \|$/);
    if (row) {
      cells.set(row[1], row[2]);
    }
  }
  return cells;
}

function discoveryProductIds(markdown, heading) {
  const productsSection = section(markdown, heading);
  const jsonBlock = productsSection.match(/```json\n([\s\S]*?)\n```/);
  assert.ok(jsonBlock, `missing JSON product example in ${heading} section`);
  return JSON.parse(jsonBlock[1]).products.map((product) => product.name);
}

function generatedResource(markdown, product, source) {
  const frontMatter = markdown.match(/^---\n([\s\S]*?)\n---\n/);
  assert.ok(frontMatter, `${source} must start with front matter`);
  const titleLine = frontMatter[1].match(/^title: (.+)$/m);
  assert.ok(titleLine, `${source} must declare a title`);
  const title = titleLine[1].trim();
  assert.ok(
    title === product || title.startsWith(`${product} `),
    `${source} title ${title} must start with product ${product}`,
  );
  const resource = title === product ? product : title.slice(product.length + 1);
  const actions = [...markdown.matchAll(/^## (.+)$/gm)].map((match) => match[1].trim());
  return {resource, actions};
}

async function generatedSurface(resourcesDir) {
  const products = new Map();
  const root = path.join(websiteDir, resourcesDir);
  const entries = await readdir(root, {withFileTypes: true});
  const productNames = entries.filter((entry) => entry.isDirectory()).map((entry) => entry.name);
  assert.ok(productNames.length > 0, `${resourcesDir} must contain product directories`);
  for (const product of productNames) {
    const files = (await readdir(path.join(root, product))).filter((file) => file.endsWith('.md'));
    assert.ok(files.length > 0, `${resourcesDir}/${product} must contain resource pages`);
    const resources = new Map();
    for (const file of files) {
      const source = `${resourcesDir}/${product}/${file}`;
      const {resource, actions} = generatedResource(await read(source), product, source);
      assert.ok(!resources.has(resource), `${source} duplicates resource ${resource}`);
      resources.set(resource, actions);
    }
    products.set(product, resources);
  }
  return products;
}

function coverageSurface(markdown, groupingLabel, source) {
  const products = new Map();
  const sections = markdown.split(/^## /m).slice(1);
  assert.ok(sections.length > 0, `${source} must contain product sections`);
  for (const section of sections) {
    const heading = section.split('\n', 1)[0];
    const schemaList = section.match(/^ecctl schema --list (\S+)$/m);
    assert.ok(schemaList, `${source} section ${heading} must show ecctl schema --list <product>`);
    const product = schemaList[1];
    assert.ok(!products.has(product), `${source} duplicates product section ${product}`);
    const tableLines = section.split('\n').filter((line) => line.startsWith('|'));
    assert.ok(tableLines.length >= 3, `${source} section ${heading} must list resources`);
    assert.match(tableLines[0], /^\| [^|]+ \| [^|]+ \|$/, `${source} section ${heading} has an invalid table header`);
    assert.match(tableLines[1], /^\|---\|---\|$/, `${source} section ${heading} has an invalid table separator`);
    const resources = new Map();
    for (const line of tableLines.slice(2)) {
      const row = line.match(/^\| `([^`]+)` \| (.+) \|$/);
      assert.ok(row, `${source} section ${heading} has an unparsable row: ${line}`);
      const [, resource, cell] = row;
      assert.ok(!resources.has(resource), `${source} section ${heading} duplicates resource ${resource}`);
      let actions = [];
      if (cell !== groupingLabel) {
        actions = cell.split(',').map((part) => {
          const action = part.trim().match(/^`([^`]+)`$/);
          assert.ok(action, `${source} resource ${resource} has an unparsable action cell: ${cell}`);
          return action[1];
        });
      }
      resources.set(resource, actions);
    }
    products.set(product, resources);
  }
  return products;
}

test('English and Chinese public-surface docs match generated products', async () => {
  const expected = generatedProductIds(await read(docs.products));
  assert.ok(expected.length > 0, 'generated product index must contain products');

  for (const [language, paths] of Object.entries({
    English: docs.english,
    Chinese: docs.chinese,
  })) {
    assert.deepEqual(
      quickStartProductIds(await read(paths.quickStart), paths.quickStartHeading),
      expected,
      `${language} Quick Start product table drifted from generated products`,
    );
    assert.deepEqual(
      discoveryProductIds(await read(paths.discovery), paths.discoveryHeading),
      expected,
      `${language} discovery example drifted from generated products`,
    );
  }
});

test('English and Chinese Quick Start ACR purpose covers namespaces and repositories', async () => {
  const wording = {
    English: {
      paths: docs.english,
      required: [/namespace/i, /repositor/i],
      forbidden: [/(?<!\b(?:not|never|no longer) )\bread[- ]?only/i],
    },
    Chinese: {
      paths: docs.chinese,
      required: [/命名空间/, /镜像仓库/],
      forbidden: [/(?<!(?:不再|不是|并非))只读/],
    },
  };
  for (const [language, {paths, required, forbidden}] of Object.entries(wording)) {
    const purpose = quickStartPurposeCells(await read(paths.quickStart), paths.quickStartHeading).get('acr');
    assert.ok(purpose, `${language} Quick Start must include an acr purpose cell`);
    for (const pattern of required) {
      assert.match(purpose, pattern, `${language} Quick Start acr purpose must mention ${pattern}`);
    }
    for (const pattern of forbidden) {
      assert.doesNotMatch(purpose, pattern, `${language} Quick Start acr purpose must not claim read-only access`);
    }
  }
});

test('English and Chinese resource coverage match generated resource references', async () => {
  for (const [language, paths] of Object.entries(coverage)) {
    const expected = await generatedSurface(paths.resources);
    const actual = coverageSurface(await read(paths.page), paths.groupingLabel, paths.page);
    assert.deepEqual(
      [...actual.keys()].sort(),
      [...expected.keys()].sort(),
      `${language} resource coverage products drifted from generated references`,
    );
    for (const [product, resources] of expected) {
      const actualResources = actual.get(product);
      assert.deepEqual(
        [...actualResources.keys()].sort(),
        [...resources.keys()].sort(),
        `${language} ${product} coverage resources drifted from generated references`,
      );
      for (const [resource, actions] of resources) {
        assert.deepEqual(
          [...actualResources.get(resource)].sort(),
          [...actions].sort(),
          `${language} ${product} ${resource} coverage actions drifted from generated references`,
        );
      }
    }
  }
});
