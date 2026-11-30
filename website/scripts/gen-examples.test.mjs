import assert from 'node:assert/strict';
import test from 'node:test';

import {
  examplesPage,
  orderResources,
  resourceCommandPath,
  resourceExamplesSection,
} from './gen-examples-lib.mjs';

const english = {
  title: (name) => `${name} examples`,
  intro: 'Commands match `ecctl examples <topic>` verbatim.',
  productExamples: (name) => `Product examples from \`ecctl examples ${name}\`:`,
};

const chinese = {
  title: (name) => `${name} 示例`,
  intro: '以下命令与 `ecctl examples <topic>` 的输出逐字一致。',
  productExamples: (name) => `产品级示例，来自 \`ecctl examples ${name}\`：`,
};

test('resourceCommandPath mirrors reference page titles', () => {
  assert.equal(resourceCommandPath('ecs', {name: 'instance'}), 'ecs instance');
  assert.equal(resourceCommandPath('vpc', {name: 'vpc'}), 'vpc');
  assert.equal(resourceCommandPath('sandbox', {name: 'sandbox'}), 'sandbox');
  assert.equal(
    resourceCommandPath('ack', {name: 'config', parent: 'inspect'}),
    'ack inspect config',
  );
  assert.equal(
    resourceCommandPath('ack', {name: 'instance', parent: 'policy'}),
    'ack policy instance',
  );
});

test('orderResources starts ecs with instance and keeps the remaining order', () => {
  const resources = [
    {name: 'assistant'},
    {name: 'disk'},
    {name: 'instance'},
    {name: 'zone'},
  ];
  assert.deepEqual(
    orderResources('ecs', resources).map((r) => r.name),
    ['instance', 'assistant', 'disk', 'zone'],
  );
  assert.deepEqual(
    orderResources('vpc', resources).map((r) => r.name),
    ['assistant', 'disk', 'instance', 'zone'],
  );
});

test('resourceExamplesSection renders the heading, description, and verbatim commands', () => {
  const got = resourceExamplesSection(
    'ecs',
    {name: 'instance'},
    'Manage instance resources',
    [
      'ecctl ecs instance list --filter status=Running',
      'ecctl ecs instance delete <instance-id>',
    ],
  );
  assert.equal(
    got,
    '## ecs instance\n\nManage instance resources\n\n```bash\n' +
      'ecctl ecs instance list --filter status=Running\n' +
      'ecctl ecs instance delete <instance-id>\n```',
  );
});

test('resourceExamplesSection omits an empty description and rejects empty examples', () => {
  const got = resourceExamplesSection('vpc', {name: 'vpc'}, '', ['ecctl vpc list']);
  assert.equal(got, '## vpc\n\n```bash\necctl vpc list\n```');
  assert.throws(() => resourceExamplesSection('vpc', {name: 'vpc'}, '', []), /non-empty/);
  assert.throws(
    () => resourceExamplesSection('vpc', {name: 'vpc'}, '', ['ecctl vpc list ```']),
    /code fences/,
  );
});

test('examplesPage renders front matter, product examples, and ordered sections', () => {
  const product = {name: 'ecs', description: 'Manage ECS resources'};
  const resources = orderResources('ecs', [
    {name: 'assistant'},
    {name: 'instance'},
  ]).map((resource) => ({
    resource,
    description: `desc ${resource.name}`,
    examples: [`ecctl ecs ${resource.name} list`],
  }));
  const got = examplesPage(product, ['ecctl ecs instance list'], resources, english);

  assert.match(got, /^---\ngenerated: true\n/);
  assert.match(got, /generated_by: "website\/scripts\/gen-examples\.mjs"/);
  assert.match(got, /generated_command: "make build && npm --prefix website run gen:examples"/);
  assert.match(got, /title: ecs examples\n/);
  assert.match(got, /sidebar_label: ECS\n/);
  assert.match(got, /description: "Manage ECS resources"\n/);
  assert.match(got, /# ecs examples\n\nManage ECS resources\n/);
  assert.match(got, /Product examples from `ecctl examples ecs`:\n\n```bash\necctl ecs instance list\n```/);
  const headings = [...got.matchAll(/^## (.+)$/gm)].map((match) => match[1]);
  assert.deepEqual(headings, ['ecs instance', 'ecs assistant']);
  assert.ok(got.endsWith('\n'));
});

test('examplesPage renders Chinese titles and intro', () => {
  const product = {name: 'vpc', description: '管理 VPC 资源'};
  const resources = [
    {resource: {name: 'vpc'}, description: '管理 VPC', examples: ['ecctl vpc list']},
  ];
  const got = examplesPage(product, ['ecctl vpc list'], resources, chinese);
  assert.match(got, /title: vpc 示例\n/);
  assert.match(got, /# vpc 示例\n\n管理 VPC 资源\n/);
  assert.match(got, /产品级示例，来自 `ecctl examples vpc`：/);
  assert.match(got, /## vpc\n\n管理 VPC\n/);
});
