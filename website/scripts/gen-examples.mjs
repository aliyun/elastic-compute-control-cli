// Generates per-product example pages from `ecctl examples`.
//
// examples is the source of truth for invocation samples, so these pages are
// generated rather than hand-written. Re-run after changing resource specs:
//
//   make build            # refresh ./bin/ecctl
//   npm --prefix website run gen:examples
//
// Override the binary with ECCTL_BIN. The generated Markdown is committed.
// Pages always use the built-in public surface: ECCTL_SPEC_DIR must be unset.

import {execFileSync} from 'node:child_process';
import {mkdirSync, writeFileSync, readFileSync, rmSync} from 'node:fs';
import {dirname, join} from 'node:path';
import {fileURLToPath} from 'node:url';

import {examplesPage, orderResources} from './gen-examples-lib.mjs';

const SCRIPT_DIR = dirname(fileURLToPath(import.meta.url));
const WEBSITE_DIR = join(SCRIPT_DIR, '..');
const ECCTL = process.env.ECCTL_BIN || join(WEBSITE_DIR, '..', 'bin', 'ecctl');

if (process.env.ECCTL_SPEC_DIR) {
  throw new Error('gen:examples must use the built-in public specs; unset ECCTL_SPEC_DIR');
}

const LOCALES = [
  {
    lang: 'en',
    dir: join(WEBSITE_DIR, 'docs', 'examples'),
    t: {
      title: (name) => `${name} examples`,
      intro:
        'Every command below matches the public-surface output of `ecctl examples <topic>` verbatim. See the [resource reference](../reference/products.md) for parameters and behavior.',
      productExamples: (name) => `Product examples from \`ecctl examples ${name}\`:`,
    },
  },
  {
    lang: 'zh-CN',
    dir: join(
      WEBSITE_DIR,
      'i18n',
      'zh-Hans',
      'docusaurus-plugin-content-docs',
      'current',
      'examples',
    ),
    t: {
      title: (name) => `${name} 示例`,
      intro:
        '以下命令与公共面 `ecctl examples <topic>` 的输出逐字一致。参数与行为见[资源参考](../reference/products.md)。',
      productExamples: (name) => `产品级示例，来自 \`ecctl examples ${name}\`：`,
    },
  },
];

function cli(args, lang) {
  const out = execFileSync(ECCTL, ['--lang', lang, '--output', 'json', ...args], {
    encoding: 'utf8',
    maxBuffer: 32 * 1024 * 1024,
  });
  return JSON.parse(out);
}

function run() {
  for (const locale of LOCALES) {
    rmSync(locale.dir, {recursive: true, force: true});
    mkdirSync(locale.dir, {recursive: true});

    const products = cli(['schema', '--list'], locale.lang).products;
    for (const product of products) {
      const detail = cli(['schema', '--list', product.name], locale.lang);
      const productExamples = cli(['examples', product.name], locale.lang).examples;
      const resources = orderResources(product.name, detail.resources).map((resource) => {
        const payload = cli(['examples', `${product.name}.${resource.name}`], locale.lang);
        return {
          resource,
          description: payload.description || '',
          examples: payload.examples,
        };
      });
      const page = examplesPage(product, productExamples, resources, locale.t);
      writeFileSync(join(locale.dir, `${product.name}.md`), page);
      console.log(`[${locale.lang}] ${product.name}: ${resources.length} resources`);
    }
  }
  writeZhCategoryLabel();
  console.log('example pages generated.');
}

// Docusaurus translates sidebar category labels through the docs translation
// file, so keep the zh-Hans Examples label in sync on every run, mirroring how
// gen-reference.mjs maintains the product category labels.
function writeZhCategoryLabel() {
  const path = join(
    WEBSITE_DIR,
    'i18n',
    'zh-Hans',
    'docusaurus-plugin-content-docs',
    'current.json',
  );
  const data = JSON.parse(readFileSync(path, 'utf8'));
  data['sidebar.docsSidebar.category.Examples'] = {
    message: '示例',
    description: "The label for category 'Examples' in sidebar 'docsSidebar'",
  };
  writeFileSync(path, JSON.stringify(data, null, 2) + '\n');
}

run();
