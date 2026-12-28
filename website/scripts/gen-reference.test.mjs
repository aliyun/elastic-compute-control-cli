import assert from 'node:assert/strict';
import test from 'node:test';

import * as referenceGenerator from './gen-reference-lib.mjs';

const {apiTable, escCell} = referenceGenerator;

test('only the direct sandbox fork is omitted from reference generation', () => {
  const actions = ['refresh', 'fork', 'snapshot'];
  const documented = (schema_id) => referenceGenerator.documentedActions({schema_id, actions});
  assert.deepEqual(documented('sandbox.sandbox'), ['refresh', 'snapshot']);
  assert.deepEqual(documented('sandbox.template'), ['refresh', 'fork', 'snapshot']);
  assert.deepEqual(documented('agentrun.sandbox'), ['refresh', 'fork', 'snapshot']);
});

const english = {
  apiHeader: '| API | When called | Purpose |\n|---|---|---|',
  repeated: 'repeated',
  cached: 'cached; no additional request',
  annotate: (purpose, note) => `${purpose} (${note})`,
};

const chinese = {
  apiHeader: '| API | 调用时机 | 用途 |\n|---|---|---|',
  repeated: '重复调用',
  cached: '复用等待结果，不额外请求',
  annotate: (purpose, note) => `${purpose}（${note}）`,
};

const action = {
  api_calls: [
    {
      api: 'CreateThing',
      phase: 'operation',
      condition_description: 'Every time the command runs.',
      purpose: 'Create the thing.',
    },
    {
      api: 'DescribeThing',
      phase: 'wait',
      condition: '!(input.no_wait)',
      condition_description: 'When `--no-wait` is not specified.',
      purpose: 'Wait for the thing.',
      repeated: true,
    },
    {
      api: 'DescribeThing',
      phase: 'readback',
      condition: '!(input.no_wait)',
      condition_description: 'When `--no-wait` is not specified.',
      purpose: 'Return the final thing.',
      cached: true,
    },
  ],
};

test('escCell escapes existing backslashes before Markdown table separators', () => {
  assert.equal(
    escCell(String.raw`C:\tmp\file|next`),
    String.raw`C:\\tmp\\file\|next`,
  );
});

test('apiTable renders English conditions, repeated polling, and cached readback', () => {
  const got = apiTable(action, english);
  assert.match(got, /^\| API \| When called \| Purpose \|/);
  assert.match(got, /\| `CreateThing` \| Every time the command runs\. \| Create the thing\. \|/);
  assert.match(got, /When `--no-wait` is not specified\. \| Wait for the thing\. \(repeated\)/);
  assert.match(got, /Return the final thing\. \(cached; no additional request\)/);
});

test('apiTable renders Chinese condition and execution annotations', () => {
  const localized = {
    ...action,
    api_calls: action.api_calls.map((call) => ({
      ...call,
      condition_description: call.condition ? '未指定 `--no-wait` 时' : '每次执行命令时',
      purpose: '用途',
    })),
  };
  const got = apiTable(localized, chinese);
  assert.match(got, /^\| API \| 调用时机 \| 用途 \|/);
  assert.match(got, /未指定 `--no-wait` 时 \| 用途（重复调用）/);
  assert.match(got, /用途（复用等待结果，不额外请求）/);
});

test('apiTable omits empty API call sections', () => {
  assert.equal(apiTable({api_calls: []}, english), '');
  assert.equal(apiTable({}, english), '');
});

test('apiTable renders the schema condition description instead of raw DSL', () => {
  const got = apiTable({
    api_calls: [{
      api: 'UpdateThing',
      phase: 'wait',
      condition: '(has(input.name) || has(input.description)) && !(input.no_wait)',
      condition_description: 'When either `--name` or `--description` is specified and `--no-wait` is not specified.',
      purpose: 'Wait for the thing.',
    }],
  }, english);

  assert.match(got, /When either `--name` or `--description` is specified and `--no-wait` is not specified\./);
  assert.doesNotMatch(got, /has\(|input\./);
});

test('apiTable rejects a non-empty raw condition without a human description', () => {
  assert.throws(() => apiTable({
    api_calls: [{
      api: 'UpdateThing',
      phase: 'operation',
      condition: 'mystery(input.name)',
      purpose: 'Update the thing.',
    }],
  }, english), /UpdateThing.*mystery\(input\.name\)/);
});

test('productIndexPage renders localized tables with ordered resource descriptions', () => {
  const products = [
    {
      name: 'ecs',
      description: 'Manage compute resources.',
      resources: [
        {name: 'instance', description: 'Manage instances | safely'},
        {parent: 'policy', name: 'version', description: 'Manage policy versions'},
      ],
    },
    {
      name: 'vpc',
      description: 'Manage networks.',
      resources: [{name: 'vpc', description: 'Manage VPCs'}],
    },
  ];
  const chineseProducts = [
    {
      name: 'ecs',
      description: '管理计算资源。',
      resources: [
        {name: 'instance', description: '管理实例资源'},
        {parent: 'policy', name: 'version', description: '管理策略版本'},
      ],
    },
  ];
  const englishIndex = {
    title: 'Products',
    description: 'Browse every public product and resource supported by ecctl.',
    intro: 'Select a product or open a resource reference directly.',
    resourceCount: (count) => `${count} resources`,
    resourceHeader: 'Resource',
    descriptionHeader: 'Description',
  };
  const chineseIndex = {
    title: '产品',
    description: '浏览 ecctl 支持的全部公开产品和资源。',
    intro: '选择产品，或直接打开资源参考。',
    resourceCount: (count) => `${count} 个资源`,
    resourceHeader: '资源',
    descriptionHeader: '描述',
  };

  const render = referenceGenerator.productIndexPage;
  const englishPage = render?.(products, englishIndex) ?? '';
  const chinesePage = render?.(chineseProducts, chineseIndex) ?? '';

  assert.equal(
    englishPage,
    `---
generated: true
generated_by: "website/scripts/gen-reference.mjs"
generated_command: "make build && npm --prefix website run gen:reference"
title: Products
description: "Browse every public product and resource supported by ecctl."
---

# Products

Select a product or open a resource reference directly.

## [ECS](../category/ecs)

Manage compute resources.

**2 resources**

| Resource | Description |
|---|---|
| [instance](./resources/ecs/instance.md) | Manage instances \\| safely |
| [policy version](./resources/ecs/policy-version.md) | Manage policy versions |

## [VPC](../category/vpc)

Manage networks.

**1 resources**

| Resource | Description |
|---|---|
| [vpc](./resources/vpc/vpc.md) | Manage VPCs |
`,
  );
  assert.match(chinesePage, /^---\ngenerated: true\ngenerated_by: "website\/scripts\/gen-reference\.mjs"\ngenerated_command: "make build && npm --prefix website run gen:reference"\ntitle: 产品\n/);
  assert.match(chinesePage, /浏览 ecctl 支持的全部公开产品和资源。/);
  assert.match(chinesePage, /\*\*2 个资源\*\*/);
  assert.match(chinesePage, /\| 资源 \| 描述 \|/);
  assert.match(chinesePage, /\| \[policy version\]\(\.\/resources\/ecs\/policy-version\.md\) \| 管理策略版本 \|/);
});

test('productIndexPage rejects resources without localized descriptions', () => {
  assert.throws(
    () => referenceGenerator.productIndexPage(
      [{name: 'ecs', resources: [{name: 'instance'}]}],
      {
        title: 'Products',
        description: 'Products.',
        intro: 'Products.',
        resourceCount: (count) => `${count} resources`,
        resourceHeader: 'Resource',
        descriptionHeader: 'Description',
      },
    ),
    /ecs\/instance.*description/,
  );
});
