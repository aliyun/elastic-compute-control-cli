import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import path from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const websiteDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const repoDir = path.resolve(websiteDir, '..');

const pages = {
  English: 'docs/user-guide/sandbox-editions.md',
  Chinese: 'i18n/zh-Hans/docusaurus-plugin-content-docs/current/user-guide/sandbox-editions.md',
};

const headingPairs = [
  ['Edition Mapping', '版本对应关系'],
  ['Conventions and Prerequisites', '约定与前置条件'],
  ['Container Edition (ACS): Connection', '容器版（ACS）：配置连接'],
  ['Container Edition (ACS): Complete Example', '容器版（ACS）：完整示例'],
  ['Container Edition (ACS): Capability Boundaries', '容器版（ACS）：能力边界'],
  ['Speed Edition (FC): Connection', '极速版（FC）：配置连接'],
  ['Speed Edition (FC): Teams, Keys, and Quotas', '极速版（FC）：团队、密钥与配额'],
  ['Speed Edition (FC): Templates and Sandboxes', '极速版（FC）：模板与沙箱'],
  ['Speed Edition (FC): Volumes and Cleanup', '极速版（FC）：存储卷与清理'],
  ['Capability Differences and Sources', '能力差异与依据'],
];

const subresources = new Set([
  'template',
  'template-cache',
  'team',
  'quota',
  'volume',
  'api-key',
]);

const sandboxOperations = new Set([
  'sandbox.sandbox.list',
  'sandbox.sandbox.get',
  'sandbox.sandbox.create',
  'sandbox.sandbox.update',
  'sandbox.sandbox.delete',
  'sandbox.sandbox.pause',
  'sandbox.sandbox.resume',
  'sandbox.sandbox.snapshot',
  'sandbox.template.list',
  'sandbox.template.get',
  'sandbox.template.create',
  'sandbox.template.delete',
  'sandbox.team.list',
  'sandbox.team.create',
  'sandbox.team.get',
  'sandbox.team.delete',
  'sandbox.api-key.create',
  'sandbox.api-key.get',
  'sandbox.api-key.update',
  'sandbox.api-key.delete',
  'sandbox.quota.get',
  'sandbox.quota.update',
  'sandbox.volume.create',
  'sandbox.volume.list',
  'sandbox.volume.get',
  'sandbox.volume.update',
  'sandbox.volume.delete',
  'sandbox.template-cache.create',
  'sandbox.template-cache.get',
  'sandbox.template-cache.list',
  'sandbox.template-cache.delete',
]);

const secretPatterns = [
  /e2b_[0-9a-f]{8,}/i,
  /LTAI[0-9A-Za-z]{10,}/,
  /\b\d{16}\b/,
  /-----BEGIN [A-Z ]*PRIVATE KEY-----/,
];

async function read(relativePath, base = websiteDir) {
  return readFile(path.join(base, relativePath), 'utf8');
}

function sectionHeadings(markdown) {
  return [...markdown.matchAll(/^## (.+)$/gm)].map((match) => match[1]);
}

function codeBlocks(markdown, language) {
  const pattern = new RegExp(`\`\`\`${language}\\n([\\s\\S]*?)\\n\`\`\``, 'g');
  return [...markdown.matchAll(pattern)].map((match) => match[1]);
}

function ecctlCommands(markdown) {
  return codeBlocks(markdown, 'bash')
    .flatMap((block) => block.split('\n'))
    .filter((line) => line.startsWith('ecctl '));
}

function operationOf(command) {
  const tokens = command.split(/\s+/);
  assert.match(tokens[1], /^(sbx|sandbox)$/, `not a sandbox command: ${command}`);
  if (subresources.has(tokens[2])) {
    return `sandbox.${tokens[2]}.${tokens[3]}`;
  }
  return `sandbox.sandbox.${tokens[2]}`;
}

test('sandbox editions headings correspond one-to-one across locales', async () => {
  const english = sectionHeadings(await read(pages.English));
  const chinese = sectionHeadings(await read(pages.Chinese));
  assert.deepEqual(english, headingPairs.map(([en]) => en));
  assert.deepEqual(chinese, headingPairs.map(([, zh]) => zh));
});

test('sandbox editions code blocks are identical across locales', async () => {
  const english = await read(pages.English);
  const chinese = await read(pages.Chinese);
  for (const language of ['bash', 'json']) {
    const englishBlocks = codeBlocks(english, language);
    const chineseBlocks = codeBlocks(chinese, language);
    assert.ok(englishBlocks.length > 0, `missing ${language} blocks`);
    assert.deepEqual(chineseBlocks, englishBlocks, `${language} blocks must match across locales`);
  }
  for (const block of codeBlocks(english, 'json')) {
    assert.doesNotThrow(() => JSON.parse(block), 'json blocks must parse');
  }
});

test('sandbox editions ecctl commands match across locales and the public surface', async () => {
  const english = ecctlCommands(await read(pages.English));
  const chinese = ecctlCommands(await read(pages.Chinese));
  assert.ok(english.length > 0, 'page must contain ecctl commands');
  assert.deepEqual(chinese, english, 'ecctl commands must match across locales');
  for (const command of english) {
    const operation = operationOf(command);
    assert.ok(sandboxOperations.has(operation), `unknown public operation: ${operation}`);
  }
});

test('sandbox editions pages contain placeholders and no secret-like values', async () => {
  for (const [language, page] of Object.entries(pages)) {
    const markdown = await read(page);
    assert.ok(markdown.includes('<template-id>'), `${language} page must keep placeholders`);
    for (const pattern of secretPatterns) {
      assert.doesNotMatch(markdown, pattern, `${language} page matches secret pattern ${pattern}`);
    }
  }
});

test('sidebar lists sandbox editions inside User Guide', async () => {
  const sidebar = await read('sidebars.ts');
  const userGuide = sidebar.indexOf("label: 'User Guide'");
  const examples = sidebar.indexOf("label: 'Examples'");
  assert.ok(userGuide !== -1 && examples !== -1 && userGuide < examples);
  assert.ok(
    sidebar.slice(userGuide, examples).includes("'user-guide/sandbox-editions'"),
    'User Guide must list sandbox-editions',
  );
});

test('trial guide and README point to the sandbox editions page', async () => {
  const trialGuide = await read('docs/sandbox-guide.zh-CN.md', repoDir);
  assert.match(trialGuide, /时效声明/, 'trial guide must carry a staleness notice');
  assert.match(trialGuide, /user-guide\/sandbox-editions/, 'trial guide must link the editions page');
  const readme = await read('README.md', repoDir);
  assert.match(readme, /user-guide\/sandbox-editions/, 'README must link the editions page');
});
