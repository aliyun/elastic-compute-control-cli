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

const inlineCommandSpan = new RegExp(
  '`([^`]*(?:ecctl|' + [...productAliases.keys()].join('|') + ') [^`]*)`',
  'g',
);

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

function aliasCommandWordsOf(surface, resourceGroups) {
  const words = new Set();
  for (const group of resourceGroups) {
    words.add(group.split(' ')[1]);
  }
  for (const key of surface.keys()) {
    const tokens = key.split(' ');
    if (tokens.length === 2) {
      words.add(tokens[1]);
    }
  }
  return words;
}

const commandWrappers = new Set([
  'env',
  'sudo',
  'time',
  'nohup',
  'command',
  'exec',
  'nice',
  'stdbuf',
]);

const commandKeywords = new Set(['then', 'do', 'else', 'elif', '!', 'if', 'while', 'until']);

const ecctlAnchor = /(?:^|\/)ecctl$/;
const aliasAnchor = new RegExp('(?:^|/)(?:' + [...productAliases.keys()].join('|') + ')$');

function isCommandAnchor(token) {
  return ecctlAnchor.test(token) || aliasAnchor.test(token);
}

function maskQuotes(text) {
  return text
    .replace(/"(?:\\.|[^"\\])*"/g, '""')
    .replace(/'(?:\\.|[^'\\])*'/g, "''");
}

function stripTrailingComment(text, initialQuote = null) {
  let quote = initialQuote;
  for (let index = 0; index < text.length; index += 1) {
    const char = text[index];
    if (quote) {
      if (char === '\\' && quote === '"') {
        index += 1;
      } else if (char === quote) {
        quote = null;
      }
      continue;
    }
    if (char === '"' || char === "'") {
      quote = char;
      continue;
    }
    if (char === '\\') {
      index += 1;
      continue;
    }
    if (char === '#' && (index === 0 || /\s/.test(text[index - 1]))) {
      return {text: text.slice(0, index), quote};
    }
  }
  return {text, quote};
}

function splitCommandSegments(text) {
  const segments = [];
  let current = '';
  let quote = null;
  for (let index = 0; index < text.length; index += 1) {
    const char = text[index];
    if (quote) {
      current += char;
      if (char === '\\' && quote === '"' && index + 1 < text.length) {
        current += text[index + 1];
        index += 1;
      } else if (char === quote) {
        quote = null;
      }
      continue;
    }
    if (char === '"' || char === "'") {
      quote = char;
      current += char;
      continue;
    }
    if (char === '\\' && index + 1 < text.length) {
      current += char + text[index + 1];
      index += 1;
      continue;
    }
    if (
      (char === '&' && text[index + 1] === '&') ||
      (char === '|' && text[index + 1] === '|')
    ) {
      segments.push(current);
      current = '';
      index += 1;
      continue;
    }
    if (char === ';' || char === '|') {
      segments.push(current);
      current = '';
      continue;
    }
    current += char;
  }
  segments.push(current);
  return segments;
}

function globalFlagEnd(tokens, index) {
  const token = tokens[index];
  if (token === undefined) {
    return index;
  }
  const match = token.match(/^--([A-Za-z0-9-]+)(?:=|$)/);
  if (!match || !globalFlags.has(match[1])) {
    return index;
  }
  index += 1;
  const value = tokens[index];
  if (
    !token.includes('=') &&
    !booleanFlags.has(match[1]) &&
    value !== undefined &&
    !value.startsWith('-')
  ) {
    index += 1;
  }
  return index;
}

const proseWord = /^[A-Za-z]+$/;

function proseAnchorIndex(tokens) {
  for (let index = 0; index < tokens.length; index += 1) {
    if (isCommandAnchor(tokens[index])) {
      return index;
    }
    if (!proseWord.test(tokens[index])) {
      return -1;
    }
  }
  return -1;
}

function commandAnchorIndex(tokens) {
  let index = 0;
  if (tokens[index] === '$') {
    index += 1;
  }
  outer: for (;;) {
    if (index >= tokens.length) {
      return -1;
    }
    const token = tokens[index];
    if (isCommandAnchor(token)) {
      return index;
    }
    const flagEnd = globalFlagEnd(tokens, index);
    if (flagEnd !== index) {
      index = flagEnd;
      continue;
    }
    if (
      /^[A-Za-z_][A-Za-z0-9_]*=/.test(token) ||
      commandKeywords.has(token) ||
      token === '{' ||
      token === '(' ||
      /^[^\s()]+\)$/.test(token) ||
      /^[A-Za-z_][A-Za-z0-9_]*\(\)$/.test(token)
    ) {
      index += 1;
      continue;
    }
    if (!commandWrappers.has(token)) {
      return -1;
    }
    index += 1;
    while (index < tokens.length) {
      const option = tokens[index];
      if (isCommandAnchor(option)) {
        return index;
      }
      if (/^[A-Za-z_][A-Za-z0-9_]*=/.test(option) || option === '""' || option === "''") {
        index += 1;
        continue;
      }
      if (commandKeywords.has(option) || option === '{' || option === '(') {
        continue outer;
      }
      if (!option.startsWith('-')) {
        return -1;
      }
      index += 1;
      const value = tokens[index];
      if (
        value !== undefined &&
        !value.startsWith('-') &&
        !isCommandAnchor(value) &&
        !/^[A-Za-z_][A-Za-z0-9_]*=/.test(value) &&
        value !== '""' &&
        value !== "''"
      ) {
        index += 1;
      }
    }
    return -1;
  }
}

// Continuation lines join raw (backslash + newline removed, no space inserted),
// matching bash 5.3.9: `echo te\` + `mplate` -> `template`, but `echo te\` +
// `  mplate` -> `te mplate` because the continuation line keeps its leading
// whitespace. A zero-indent word split is therefore one word, while an indented
// split is a real word boundary and stays caught (#208 R202-R4-02, correcting the
// #202 R4 V12 false-positive verdict). A pure comment line is skipped without
// flushing pending, so a later flag-only line is still validated (#208 R202-03 /
// R202-R2-01 / R202-R3-01).
function commandCandidates(markdown) {
  const candidates = [];
  let fence = null;
  let pending = null;
  const pushSegments = (kind, text, line) => {
    for (const segment of splitCommandSegments(text)) {
      const trimmed = segment.trim();
      if (trimmed === '') {
        continue;
      }
      const tokens = maskQuotes(trimmed).split(/\s+/).filter(Boolean);
      if (
        commandAnchorIndex(tokens) !== -1 ||
        (kind === 'inline' && proseAnchorIndex(tokens) !== -1)
      ) {
        candidates.push({line, kind, text: trimmed});
      }
    }
  };
  const flush = () => {
    if (pending !== null) {
      pushSegments(pending.kind, pending.text, pending.line);
      pending = null;
    }
  };
  markdown.split('\n').forEach((rawLine, index) => {
    const marker = rawLine.match(/^\s*(`{3,})(.*)$/);
    if (marker) {
      flush();
      if (fence === null) {
        fence = marker[1];
      } else if (marker[1].length >= fence.length && marker[2].trim() === '') {
        fence = null;
      }
      return;
    }
    let text = rawLine.replace(/\s+$/, '');
    const carriedQuote = pending !== null ? pending.quote : null;
    const scanned = stripTrailingComment(text, carriedQuote);
    text = scanned.text;
    const continued = text.endsWith('\\');
    if (continued) {
      text = text.slice(0, -1);
    }
    const trimmed = text.trim();
    const pureComment = carriedQuote === null && /^\s*#/.test(rawLine);
    if (pending !== null) {
      if (pureComment) {
        return;
      }
      if (trimmed === '' && !continued) {
        flush();
        return;
      }
      pending.text += text;
      pending.quote = scanned.quote;
      if (!continued) {
        flush();
      }
      return;
    }
    if (trimmed === '' || pureComment) {
      return;
    }
    const line = index + 1;
    if (fence !== null) {
      if (continued) {
        pending = {line, kind: 'fence', text, quote: scanned.quote};
      } else {
        pushSegments('fence', text, line);
      }
      return;
    }
    const kind = /^ {4,}\S/.test(rawLine) ? 'indented' : 'bare';
    if (continued) {
      pending = {line, kind, text, quote: scanned.quote};
      return;
    }
    const lineStartEcctl = /^ecctl(?:\s|$)/.test(trimmed);
    if (lineStartEcctl || !rawLine.includes('`')) {
      const before = candidates.length;
      pushSegments(kind, text, line);
      if (candidates.length > before) {
        return;
      }
    }
    for (const span of rawLine.matchAll(inlineCommandSpan)) {
      pushSegments('inline', span[1], line);
    }
  });
  flush();
  return candidates;
}

function commandProblems(candidate, surface, resourceGroups) {
  const tokens = maskQuotes(candidate.text).split(/\s+/).filter(Boolean);
  let anchor = commandAnchorIndex(tokens);
  if (anchor === -1 && candidate.kind === 'inline') {
    anchor = proseAnchorIndex(tokens);
  }
  if (anchor === -1) {
    return [];
  }
  const args = tokens
    .slice(anchor + 1)
    .map((token) => productAliases.get(token) ?? token);
  const anchorProduct = productAliases.get(tokens[anchor].split('/').pop());
  if (anchorProduct) {
    args.unshift(anchorProduct);
  }
  let commandStart = 0;
  for (;;) {
    const next = globalFlagEnd(args, commandStart);
    if (next === commandStart) {
      break;
    }
    commandStart = next;
  }
  if (args[commandStart] !== 'sandbox') {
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
    if (token === '--') {
      break;
    }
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
  if (
    candidate.kind === 'inline' &&
    anchorProduct &&
    !aliasCommandWordsOf(surface, resourceGroups).has(words[1])
  ) {
    return [];
  }
  const flagProblems = (allowed, key) => {
    const problems = [];
    for (const token of args) {
      if (token === '--') {
        break;
      }
      const match = token.match(/^--([A-Za-z0-9][A-Za-z0-9._-]*)/);
      if (
        match &&
        !allowed.has(match[1]) &&
        !contractFlags.has(match[1]) &&
        !globalFlags.has(match[1])
      ) {
        problems.push(`unknown flag --${match[1]} for ${key}`);
      }
      if (/^-[A-Za-z]/.test(token) && token !== '-h') {
        problems.push(`unknown short flag ${token} for ${key}`);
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
      const groupKey = words.join(' ');
      let bestFlags = null;
      let bestRejected = Infinity;
      for (const [operationKey, operation] of surface) {
        if (!operationKey.startsWith(`${groupKey} `)) {
          continue;
        }
        let rejected = 0;
        for (const token of args) {
          if (token === '--') {
            break;
          }
          const match = token.match(/^--([A-Za-z0-9][A-Za-z0-9._-]*)/);
          if (
            match &&
            !operation.flags.has(match[1]) &&
            !contractFlags.has(match[1]) &&
            !globalFlags.has(match[1])
          ) {
            rejected += 1;
          }
        }
        if (rejected < bestRejected) {
          bestRejected = rejected;
          bestFlags = operation.flags;
        }
        if (rejected === 0) {
          break;
        }
      }
      return flagProblems(bestFlags ?? new Set(), groupKey);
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

test('sandbox documentation omits the unverified direct fork command', async () => {
  const files = ['docs/sandbox-guide.zh-CN.md', 'docs/design/sandbox/sandbox.md'];
  for (const guide of Object.values(pages)) {
    const base = path.dirname(path.dirname(guide));
    for (const page of [
      guide,
      path.join(base, 'examples/sandbox.md'),
      path.join(base, 'reference/resource-coverage.md'),
      path.join(base, 'reference/resources/sandbox/sandbox.md'),
    ]) {
      files.push(path.join('website', page));
    }
  }
  for (const file of files) {
    assert.doesNotMatch(await read(file, repoDir), /\bfork\b|ForkSandbox|分叉沙箱/i, file);
  }
});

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

test('sandbox editions guard validates alias-only command spans', async () => {
  const surface = await sandboxSurface();
  const resourceGroups = resourceGroupsOf(surface);
  const problemsFor = (markdown) =>
    commandCandidates(markdown).flatMap((candidate) =>
      commandProblems(candidate, surface, resourceGroups),
    );
  assert.deepEqual(
    problemsFor('Use `sbx api-key create` and `sbx volume update`.'),
    [],
    'legitimate alias-only spans must pass',
  );
  assert.deepEqual(
    problemsFor('Use `sbx api-key creat`.'),
    ['unknown public operation: sandbox api-key creat'],
    'misspelled alias-only operation must be caught',
  );
  assert.deepEqual(
    problemsFor('Native operations (`sbx template --openapi`).'),
    [],
    'group span with a flag of its operations must pass',
  );
  assert.deepEqual(
    problemsFor('Native operations (`sbx template --bogus`).'),
    ['unknown flag --bogus for sandbox template'],
    'group span with an unknown flag must be caught',
  );
  const english = await read(pages.English);
  const mutated = english.replace('`sbx api-key create`', '`sbx api-key creat`');
  assert.notEqual(mutated, english, 'English page must contain the alias span fixture');
  assert.ok(
    problemsFor(mutated).includes('unknown public operation: sandbox api-key creat'),
    'mutated page copy must report the unknown alias-only operation',
  );
  assert.deepEqual(
    problemsFor('Use the `sbx tool` for details.'),
    [],
    'alias prose span must pass',
  );
  assert.deepEqual(
    problemsFor('You can `run sbx tool` for details.'),
    [],
    'prose-prefixed alias prose span must pass',
  );
  assert.deepEqual(
    problemsFor('Then `run ecctl sandbox api-key creat` and `run sbx api-key creat`.'),
    [
      'unknown public operation: sandbox api-key creat',
      'unknown public operation: sandbox api-key creat',
    ],
    'prose-prefixed command-form spans must be caught',
  );
  const fenceProblems = (lines) => problemsFor('```bash\n' + lines.join('\n') + '\n```');
  assert.deepEqual(
    fenceProblems([
      'ecctl --region cn-hangzhou sandbox api-key creat',
      '--region cn-hangzhou sbx api-key creat',
    ]),
    [
      'unknown public operation: sandbox api-key creat',
      'unknown public operation: sandbox api-key creat',
    ],
    'leading global flags must not hide a misspelled operation',
  );
  assert.deepEqual(
    fenceProblems([
      'ecctl --region cn-hangzhou sandbox api-key create',
      '--region cn-hangzhou sbx api-key create',
    ]),
    [],
    'legal leading-global-flag variants must pass',
  );
  assert.deepEqual(
    fenceProblems(['./sbx lst', 'bin/sbx lst']),
    [
      'unknown public operation: sandbox lst',
      'unknown public operation: sandbox lst',
    ],
    'path-qualified alias typos must be caught',
  );
  assert.deepEqual(
    fenceProblems(['./sbx list', 'bin/sbx list']),
    [],
    'legal path-qualified aliases must pass',
  );
  assert.deepEqual(
    fenceProblems(['sbx template --cpu-count 2 --public']),
    ['unknown flag --public for sandbox template'],
    'cross-operation flag combinations must be caught',
  );
  assert.deepEqual(
    fenceProblems(['sbx template create --cpu-count 2', 'sbx template update --public']),
    [],
    'single-operation flags must pass',
  );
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
