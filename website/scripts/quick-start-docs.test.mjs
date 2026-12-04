import assert from 'node:assert/strict';
import {access, readFile} from 'node:fs/promises';
import path from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const websiteDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const pages = {
  English: {
    page: 'docs/getting-started/quick-start.md',
    buildHeading: 'Build and Check the CLI',
  },
  Chinese: {
    page: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current/getting-started/quick-start.md',
    buildHeading: '构建并检查 CLI',
  },
};

const buildSteps = [
  'make metadata-prepare',
  'make build',
  'export PATH="$PWD/bin:$PATH"',
  'command -v ecctl',
  'ecctl --version',
  'ecctl --help',
];

async function read(relativePath) {
  return readFile(path.join(websiteDir, relativePath), 'utf8');
}

function codeBlocks(markdown) {
  const pattern = /^```([^\n]*)\n([\s\S]*?)\n```[ \t]*$/gm;
  return [...markdown.matchAll(pattern)].map((match) => ({info: match[1], body: match[2]}));
}

function section(markdown, heading) {
  const marker = `## ${heading}\n`;
  const start = markdown.indexOf(marker);
  assert.notEqual(start, -1, `missing ${marker.trim()} section`);
  const contentStart = start + marker.length;
  const nextHeading = markdown.indexOf('\n## ', contentStart);
  return markdown.slice(contentStart, nextHeading === -1 ? undefined : nextHeading);
}

test('quick start intro links an existing installation guide', async () => {
  for (const [language, {page}] of Object.entries(pages)) {
    const markdown = await read(page);
    const intro = markdown.slice(0, markdown.indexOf('\n## '));
    const links = [...intro.matchAll(/\]\(([^)\s]+)\)/g)].map((match) => match[1]);
    assert.ok(links.includes('./installation.md'), `${language} intro must link ./installation.md`);
    const target = path.resolve(path.dirname(path.join(websiteDir, page)), 'installation.md');
    await access(target);
  }
});

test('quick start code blocks are identical across locales', async () => {
  const englishBlocks = codeBlocks(await read(pages.English.page));
  const chineseBlocks = codeBlocks(await read(pages.Chinese.page));
  assert.ok(englishBlocks.length > 0, 'page must contain code blocks');
  assert.deepEqual(chineseBlocks, englishBlocks, 'code blocks must match across locales');
});

test('build section puts the new binary first on PATH before any ecctl call', async () => {
  for (const [language, {page, buildHeading}] of Object.entries(pages)) {
    const blocks = codeBlocks(section(await read(page), buildHeading));
    assert.equal(blocks.length, 1, `${language} build section must have one code block`);
    assert.equal(blocks[0].info, 'bash', `${language} build block must use a bash fence`);
    assert.deepEqual(blocks[0].body.split('\n'), buildSteps, `${language} build steps drifted`);
  }
});

test('quick start commands rely on PATH-resolved ecctl, not ./bin/ecctl', async () => {
  for (const [language, {page}] of Object.entries(pages)) {
    const markdown = await read(page);
    assert.doesNotMatch(markdown, /\.\/bin\/ecctl/, `${language} page must not invoke ./bin/ecctl`);
    const lines = codeBlocks(markdown).flatMap((block) => block.body.split('\n'));
    assert.ok(
      lines.some((line) => line.startsWith('ecctl ')),
      `${language} page must contain bare ecctl commands`,
    );
  }
});
