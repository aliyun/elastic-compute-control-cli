import assert from 'node:assert/strict';
import {readFile, readdir} from 'node:fs/promises';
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

const globalFlags = new Set([
  'region',
  'profile',
  'lang',
  'output',
  'json',
  'agent-envelope',
  'no-color',
  'help',
]);

const contractFlags = new Set([
  'api-param',
  'idempotency-key',
  'no-wait',
  'timeout',
  'dry-run',
]);

const booleanFlags = new Set([
  'json',
  'agent-envelope',
  'no-color',
  'help',
  'no-wait',
  'dry-run',
]);

const productAliases = new Map([['sbx', 'sandbox']]);

const secretPatterns = [
  /e2b_[0-9a-f]{8,}/i,
  /LTAI[0-9A-Za-z]{10,}/,
  /\b\d{13,}\b/,
  /-----BEGIN [A-Z ]*PRIVATE KEY-----/,
  /\bsvc\.cluster\.local\b/i,
  /-internal\.aliyuncs\.com\b/i,
  /\bregistry-vpc[.-]/i,
  /(?:^|\n)\s*(?:current-context|client-key-data|client-certificate-data|certificate-authority-data):/,
  /(?:^|\n)\s*kind:\s*Config\b/,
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

async function sandboxSurface() {
  const referenceDir = 'docs/reference/resources/sandbox';
  const files = (await readdir(path.join(websiteDir, referenceDir)))
    .filter((file) => file.endsWith('.md'))
    .sort();
  const surface = new Map();
  for (const file of files) {
    const markdown = await read(path.join(referenceDir, file));
    for (const [, , body] of markdown.matchAll(/^## (\S+)\n([\s\S]*?)(?=^## |(?![\s\S]))/gm)) {
      const usage = body.match(/```bash\n(ecctl [^\n]*)\n```/);
      if (!usage) continue;
      const tokens = usage[1]
        .split(/\s+/)
        .slice(1)
        .filter((token) => token !== '[flags]' && !token.startsWith('<') && !token.startsWith('['));
      const flags = new Set();
      const booleans = new Set();
      for (const match of body.matchAll(/^\| `--([a-z0-9-]+)` \| ([a-z_]+)/gm)) {
        flags.add(match[1]);
        if (match[2] === 'boolean') {
          booleans.add(match[1]);
        }
      }
      surface.set(tokens.join(' '), {flags, booleans});
    }
  }
  assert.ok(surface.size > 0, 'generated sandbox reference pages must define operations');
  return surface;
}

function resourceGroupsOf(surface) {
  const groups = new Set();
  for (const key of surface.keys()) {
    const tokens = key.split(' ');
    if (tokens.length === 3) {
      groups.add(tokens.slice(0, 2).join(' '));
    }
  }
  return groups;
}

function commandText(line) {
  let text = line;
  let previous;
  do {
    previous = text;
    text = text
      .replace(/^\$\s+/, '')
      .replace(/^[A-Za-z_][A-Za-z0-9_]*=(?:"[^"]*"|'[^']*'|\S*)\s+/, '')
      .replace(/^cd\s+\S+\s*&&\s*/, '');
  } while (text !== previous);
  return /^ecctl\s/.test(text) ? text : null;
}

function commandCandidates(markdown) {
  const candidates = [];
  let fence = null;
  let pending = null;
  const flush = () => {
    if (pending !== null) {
      candidates.push(pending);
      pending = null;
    }
  };
  const start = (kind, text, line) => {
    if (text.endsWith('\\')) {
      pending = {line, kind, text: text.slice(0, -1).trimEnd()};
    } else {
      candidates.push({line, kind, text});
    }
  };
  markdown.split('\n').forEach((line, index) => {
    const marker = line.match(/^\s*(`{3,})(.*)$/);
    if (marker) {
      flush();
      if (fence === null) {
        fence = marker[1];
      } else if (marker[1].length >= fence.length && marker[2].trim() === '') {
        fence = null;
      }
      return;
    }
    const trimmed = line.trim();
    if (pending !== null) {
      const continued = trimmed.endsWith('\\');
      pending.text += ` ${continued ? trimmed.slice(0, -1).trimEnd() : trimmed}`;
      if (!continued) {
        flush();
      }
      return;
    }
    if (fence !== null) {
      if (trimmed.startsWith('#')) {
        return;
      }
      const match = /(?:^|\s)(ecctl\s.*)$/.exec(trimmed);
      if (match) {
        start('fence', match[1], index + 1);
      }
      return;
    }
    if (/^ {4,}\S/.test(line)) {
      const text = commandText(trimmed);
      if (text) {
        start('indented', text, index + 1);
        return;
      }
    }
    const bare = commandText(trimmed);
    if (bare) {
      start('bare', bare, index + 1);
      return;
    }
    for (const span of line.matchAll(/`([^`]*ecctl [^`]*)`/g)) {
      candidates.push({line: index + 1, kind: 'inline', text: span[1]});
    }
  });
  flush();
  return candidates;
}

function commandProblems(candidate, surface, resourceGroups) {
  const unquoted = candidate.text
    .replace(/"(?:\\.|[^"\\])*"/g, '""')
    .replace(/'(?:\\.|[^'\\])*'/g, "''");
  const tokens = unquoted.split(/\s+/).filter(Boolean);
  const anchor = tokens.indexOf('ecctl');
  if (anchor === -1) {
    return [];
  }
  const args = tokens
    .slice(anchor + 1)
    .map((token) => productAliases.get(token) ?? token);
  if (args[0] !== 'sandbox') {
    return [];
  }
  const booleans = new Set(booleanFlags);
  for (const operation of surface.values()) {
    for (const flag of operation.booleans) {
      booleans.add(flag);
    }
  }
  const words = [];
  for (let index = 0; index < args.length; index += 1) {
    const token = args[index];
    if (token.startsWith('--')) {
      const name = token.slice(2).split('=')[0];
      const value = args[index + 1];
      if (
        !token.includes('=') &&
        !booleans.has(name) &&
        value !== undefined &&
        !value.startsWith('-')
      ) {
        index += 1;
      }
      continue;
    }
    if (!/^[A-Za-z][A-Za-z0-9-]*$/.test(token)) {
      break;
    }
    words.push(token);
  }
  const flagProblems = (allowed, key) => {
    const problems = [];
    for (const token of args) {
      const match = token.match(/^--([A-Za-z0-9][A-Za-z0-9._-]*)/);
      if (
        match &&
        !allowed.has(match[1]) &&
        !contractFlags.has(match[1]) &&
        !globalFlags.has(match[1])
      ) {
        problems.push(`unknown flag --${match[1]} for ${key}`);
      }
    }
    return problems;
  };
  if (words.length < 2) {
    return flagProblems(new Set(), words.join(' '));
  }
  const key = [3, 2]
    .map((size) => words.slice(0, size).join(' '))
    .find((candidateKey) => surface.has(candidateKey));
  if (!key) {
    if (words.length === 2 && resourceGroups.has(words.join(' '))) {
      return flagProblems(new Set(), words.join(' '));
    }
    return [`unknown public operation: ${words.join(' ')}`];
  }
  return flagProblems(surface.get(key).flags, key);
}

function siteBaseUrl(config) {
  const url = config.match(/\burl:\s*(?:process\.env\.\w+\s*\?\?\s*)?'([^']+)'/);
  const baseUrl = config.match(/\bbaseUrl:\s*(?:process\.env\.\w+\s*\?\?\s*)?'([^']+)'/);
  assert.ok(url && baseUrl, 'docusaurus config must define url and baseUrl defaults');
  return `${url[1]}${baseUrl[1]}`;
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
  const englishMarkdown = await read(pages.English);
  const chineseMarkdown = await read(pages.Chinese);
  const english = ecctlCommands(englishMarkdown);
  const chinese = ecctlCommands(chineseMarkdown);
  assert.ok(english.length > 0, 'page must contain ecctl commands');
  assert.deepEqual(chinese, english, 'ecctl commands must match across locales');
  const surface = await sandboxSurface();
  const resourceGroups = resourceGroupsOf(surface);
  for (const [language, markdown] of [
    ['English', englishMarkdown],
    ['Chinese', chineseMarkdown],
  ]) {
    const candidates = commandCandidates(markdown);
    assert.ok(candidates.length > 0, `${language} page must contain ecctl commands`);
    for (const candidate of candidates) {
      const problems = commandProblems(candidate, surface, resourceGroups);
      assert.deepEqual(
        problems,
        [],
        `${language} line ${candidate.line} (${candidate.kind}): ${candidate.text}`,
      );
    }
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
  const base = siteBaseUrl(await read('docusaurus.config.ts'));
  const englishUrl = `${base}docs/user-guide/sandbox-editions`;
  const chineseUrl = `${base}zh-Hans/docs/user-guide/sandbox-editions`;
  const trialGuide = await read('docs/sandbox-guide.zh-CN.md', repoDir);
  assert.match(trialGuide, /时效声明/, 'trial guide must carry a staleness notice');
  assert.ok(
    trialGuide.includes(`(${chineseUrl})`),
    `trial guide must link the full ZH URL ${chineseUrl}`,
  );
  const readme = await read('README.md', repoDir);
  assert.ok(readme.includes(`(${englishUrl})`), `README must link the full EN URL ${englishUrl}`);
  assert.ok(readme.includes(`(${chineseUrl})`), `README must link the full ZH URL ${chineseUrl}`);
});
