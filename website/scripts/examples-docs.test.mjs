import assert from 'node:assert/strict';
import {readFile, readdir} from 'node:fs/promises';
import path from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const websiteDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const locales = {
  English: 'docs',
  Chinese: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current',
};

async function read(relativePath) {
  return readFile(path.join(websiteDir, relativePath), 'utf8');
}

async function publicProducts() {
  const markdown = await read('docs/reference/products.md');
  const products = [...markdown.matchAll(/^## \[([^\]]+)\]\([^\n]+\)$/gm)].map((match) =>
    match[1].toLowerCase(),
  );
  assert.ok(products.length > 0, 'generated product index must contain products');
  return products;
}

function sectionHeadings(markdown) {
  return [...markdown.matchAll(/^## (.+)$/gm)].map((match) => match[1]);
}

function bashCommands(markdown) {
  const blocks = [...markdown.matchAll(/```bash\n([\s\S]*?)\n```/g)];
  assert.ok(blocks.length > 0, 'example page must contain bash blocks');
  return blocks.flatMap((block) => block[1].split('\n'));
}

test('every public product has an example page in both locales', async () => {
  const products = await publicProducts();
  for (const [language, dir] of Object.entries(locales)) {
    const files = (await readdir(path.join(websiteDir, dir, 'examples')))
      .filter((file) => file.endsWith('.md'))
      .sort();
    assert.deepEqual(
      files,
      products.map((product) => `${product}.md`).sort(),
      `${language} example pages must cover every public product exactly`,
    );
  }
});

test('example sections cover every reference resource and ecs starts with instance', async () => {
  const products = await publicProducts();
  for (const product of products) {
    const referenceDir = path.join(websiteDir, 'docs', 'reference', 'resources', product);
    const referenceFiles = (await readdir(referenceDir)).filter((file) => file.endsWith('.md'));
    assert.ok(referenceFiles.length > 0, `${product} must have reference pages`);
    const expected = [];
    for (const file of referenceFiles) {
      const markdown = await read(`docs/reference/resources/${product}/${file}`);
      const title = markdown.match(/^# (.+)$/m);
      assert.ok(title, `reference page ${product}/${file} is missing its title`);
      expected.push(title[1]);
    }
    for (const [language, dir] of Object.entries(locales)) {
      const markdown = await read(`${dir}/examples/${product}.md`);
      const headings = sectionHeadings(markdown);
      assert.deepEqual(
        [...headings].sort(),
        [...expected].sort(),
        `${language} ${product} example sections must match the reference resources`,
      );
      if (product === 'ecs') {
        assert.equal(headings[0], 'ecs instance', `${language} ecs must start with instance`);
      }
    }
  }
});

test('example commands are ecctl invocations and identical across locales', async () => {
  const products = await publicProducts();
  for (const product of products) {
    const english = bashCommands(await read(`docs/examples/${product}.md`));
    const chinese = bashCommands(
      await read(`${locales.Chinese}/examples/${product}.md`),
    );
    assert.deepEqual(chinese, english, `${product} commands must match across locales`);
    for (const command of english) {
      assert.match(command, /^ecctl \S/, `${product} has a non-ecctl example line: ${command}`);
    }
  }
});

test('sidebar places Examples between User Guide and Reference with ecs first', async () => {
  const sidebar = await read('sidebars.ts');
  const userGuide = sidebar.indexOf("label: 'User Guide'");
  const examples = sidebar.indexOf("label: 'Examples'");
  const reference = sidebar.indexOf("label: 'Reference'");
  assert.ok(userGuide !== -1 && examples !== -1 && reference !== -1);
  assert.ok(userGuide < examples && examples < reference, 'Examples must sit between the two');
  const items = [...sidebar.slice(examples, reference).matchAll(/'examples\/([a-z-]+)'/g)].map(
    (match) => match[1],
  );
  assert.equal(items[0], 'ecs');
  assert.deepEqual(items.slice(1), [...items.slice(1)].sort());
});

test('zh-Hans sidebar translates the Examples category label', async () => {
  const data = JSON.parse(
    await read('i18n/zh-Hans/docusaurus-plugin-content-docs/current.json'),
  );
  const label = data['sidebar.docsSidebar.category.Examples'];
  assert.ok(label, 'missing Examples category translation');
  assert.equal(label.message, '示例');
});
