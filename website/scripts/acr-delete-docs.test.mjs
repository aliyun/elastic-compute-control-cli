import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import path from 'node:path';
import test from 'node:test';
import {fileURLToPath} from 'node:url';

const websiteDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const zhReferenceDir =
  'i18n/zh-Hans/docusaurus-plugin-content-docs/current/reference/resources/acr';

const pages = [
  {
    resource: 'namespace',
    lang: 'en',
    path: 'docs/reference/resources/acr/namespace.md',
    usage: 'ecctl acr namespace delete <name> [flags]',
    summary: 'Delete a namespace.',
    apiHeader: '| API | When called | Purpose |',
    preflightApi: 'ListRepository',
    preflightRow:
      '| `ListRepository` | When `--force` is not specified. | Confirm the namespace is empty before deleting it without --force; reject responses that prove repositories exist or do not prove it empty |',
    parameterHeader: '| Parameter | Type | Required | Description |',
    forceRow:
      '| `--force` | boolean |  | allow cascading deletion of repositories and images in the namespace (default: `false`) |',
    prosePatterns: [
      /The empty-namespace check and the deletion are separate API calls/,
      /even without --force this is not an atomic delete-only-if-empty operation/,
      /repositories created or images pushed by other clients between the check and the deletion can still be cascade-deleted by the server/,
      /Pause pipelines, automatic repository creation, and other writers that target this namespace before deleting it\./,
    ],
  },
  {
    resource: 'namespace',
    lang: 'zh-CN',
    path: `${zhReferenceDir}/namespace.md`,
    usage: 'ecctl acr namespace delete <name> [flags]',
    summary: '删除命名空间。',
    apiHeader: '| API | 调用时机 | 用途 |',
    preflightApi: 'ListRepository',
    preflightRow:
      '| `ListRepository` | 未指定 `--force` 时 | 未加 --force 删除前确认命名空间为空；确有仓库或无法证空时拒绝删除 |',
    parameterHeader: '| 参数 | 类型 | 必填 | 说明 |',
    forceRow:
      '| `--force` | boolean |  | 允许级联删除命名空间下的仓库与镜像（默认：`false`） |',
    prosePatterns: [
      /空命名空间检查与删除是两次独立的 API 调用/,
      /即使不加 --force，也不是原子的「仅空才删」操作/,
      /检查与删除之间其他客户端新建的仓库或推送的镜像仍可能被服务端级联删除/,
      /删除前请暂停面向该命名空间的流水线、自动建仓与其他写入者。/,
    ],
  },
  {
    resource: 'repository',
    lang: 'en',
    path: 'docs/reference/resources/acr/repository.md',
    usage: 'ecctl acr repository delete <id> [flags]',
    summary: 'Delete repository.',
    apiHeader: '| API | When called | Purpose |',
    preflightApi: 'ListRepoTag',
    preflightRow:
      '| `ListRepoTag` | When `--force` does not equal `true`. | Confirm the repository holds no images across all pages before deleting it without --force. |',
    parameterHeader: '| Parameter | Type | Required | Description |',
    forceRow:
      '| `--force` | boolean |  | skip the empty-repository check and confirm that deleting the repository also deletes all its images (default: `false`) |',
    prosePatterns: [
      /The empty-repository check and the deletion are separate API calls/,
      /even without --force this is not an atomic delete-only-if-empty operation/,
      /images pushed by other clients between the check and the deletion can still be cascade-deleted by the server/,
      /Pause pipelines and other clients that push images to this repository before deleting it\./,
    ],
  },
  {
    resource: 'repository',
    lang: 'zh-CN',
    path: `${zhReferenceDir}/repository.md`,
    usage: 'ecctl acr repository delete <id> [flags]',
    summary: '删除镜像仓库。',
    apiHeader: '| API | 调用时机 | 用途 |',
    preflightApi: 'ListRepoTag',
    preflightRow:
      '| `ListRepoTag` | `--force` 不等于 `true` 时 | 未加 --force 删除前，逐页确认仓库内没有镜像。 |',
    parameterHeader: '| 参数 | 类型 | 必填 | 说明 |',
    forceRow:
      '| `--force` | boolean |  | 跳过空仓库检查，并确认删除仓库会一并删除其下所有镜像（默认：`false`） |',
    prosePatterns: [
      /空仓库检查与删除是两次独立的 API 调用/,
      /即使不加 --force，也不是原子的「仅空才删」操作/,
      /检查与删除之间其他客户端推送的镜像仍可能被服务端级联删除/,
      /删除前请暂停向该仓库推送镜像的流水线与其他写入者。/,
    ],
  },
];

function deleteBlocks(content, relativePath, usage) {
  const match = content.match(/^## delete\n([\s\S]*?)(?=^## |(?![\s\S]))/m);
  assert.ok(match, `missing ## delete section in ${relativePath}`);
  const lines = match[1].trim().split('\n');
  assert.ok(
    lines[0] === '```bash',
    `unexpected delete usage fence in ${relativePath}`,
  );
  const fenceEnd = lines.indexOf('```', 1);
  assert.ok(
    fenceEnd !== -1,
    `unterminated delete usage fence in ${relativePath}`,
  );
  const usageBody = lines
    .slice(1, fenceEnd)
    .filter((line) => line.trim().length > 0);
  assert.deepEqual(
    usageBody,
    [usage],
    `unexpected delete usage command in ${relativePath}`,
  );
  const blocks = lines
    .slice(fenceEnd + 1)
    .join('\n')
    .trim()
    .split('\n\n')
    .filter((block) => block.length > 0);
  const prose = blocks[0];
  assert.ok(
    prose && !prose.startsWith('- ') && !prose.startsWith('|'),
    `delete description prose must be the first block after the usage fence in ${relativePath}`,
  );
  return {prose, blocks};
}

for (const page of pages) {
  test(`acr ${page.resource} delete reference (${page.lang}) documents the non-atomic preflight`, async () => {
    const content = await readFile(path.join(websiteDir, page.path), 'utf8');
    const {prose, blocks} = deleteBlocks(content, page.path, page.usage);

    assert.ok(
      prose.startsWith(page.summary),
      `delete description must keep the short summary in ${page.path}`,
    );
    for (const pattern of page.prosePatterns) {
      assert.match(prose, pattern, `delete prose in ${page.path}`);
    }

    const apiTable = blocks.find((block) => block.startsWith(page.apiHeader));
    assert.ok(apiTable, `missing delete API table in ${page.path}`);
    const preflightRow = apiTable
      .split('\n')
      .find((line) => line.startsWith(`| \`${page.preflightApi}\` |`));
    assert.ok(
      preflightRow,
      `missing ${page.preflightApi} preflight row in ${page.path}`,
    );
    assert.equal(
      preflightRow,
      page.preflightRow,
      `preflight row must keep the exact blocking-delete wording in ${page.path}`,
    );

    const parameterTable = blocks.find((block) =>
      block.startsWith(page.parameterHeader),
    );
    assert.ok(
      parameterTable,
      `missing delete parameter table in ${page.path}`,
    );
    const forceRow = parameterTable
      .split('\n')
      .find((line) => line.startsWith('| `--force` |'));
    assert.ok(
      forceRow,
      `missing --force parameter row in ${page.path}`,
    );
    assert.equal(
      forceRow,
      page.forceRow,
      `--force parameter row must keep the exact cascade-delete wording in ${page.path}`,
    );
  });
}

const instancePages = [
  {
    lang: 'en',
    path: 'docs/reference/resources/acr/instance.md',
    summary: 'Delete (refund and release) an enterprise edition instance.',
    apiHeader: '| API | When called | Purpose |',
    parameterHeader: '| Parameter | Type | Required | Description |',
    deleteOptionRow:
      "| `--delete-option` | string |  | residual resource cleanup option; repeatable. default-oss-bucket deletes the instance's default OSS bucket only after the instance is released, ownership is confirmed, and the bucket is empty |",
    prosePatterns: [
      /OSS storage is retained by default/,
      /Cleanup conflicts with --no-wait and runs only after the instance is released/,
      /`<instance-id>-registry`/,
      /no objects, versions, delete markers, or pending multipart uploads/,
      /OSS DeleteBucket re-validates emptiness server-side/,
      /Custom, unverified, or non-empty buckets are retained with a reason for manual cleanup/,
      /Refund and cleanup are reported separately in delete_option_results/,
      /a cleanup failure preserves the refund order_id and exits 2/,
      /oss:GetBucketInfo, oss:ListObjects, oss:ListObjectVersions, oss:ListMultipartUploads, and oss:DeleteBucket/,
      /bss:RefundBatchRemainRefund and cr:ListInstance/,
    ],
  },
  {
    lang: 'zh-CN',
    path: `${zhReferenceDir}/instance.md`,
    summary: '删除（退订释放）企业版实例。',
    apiHeader: '| API | 调用时机 | 用途 |',
    parameterHeader: '| 参数 | 类型 | 必填 | 说明 |',
    deleteOptionRow:
      '| `--delete-option` | string |  | 残留资源清理选项，可重复。default-oss-bucket 在实例已释放、默认桶归属已确认且桶为空时才删除该实例的默认 OSS Bucket |',
    prosePatterns: [
      /OSS 存储默认保留/,
      /清理与 --no-wait 互斥，且仅在实例已释放后执行/,
      /`<实例ID>-registry`/,
      /无对象、历史版本、删除标记、未完成分片上传/,
      /OSS DeleteBucket 服务端再次校验空桶/,
      /自定义桶、归属无法核验的桶与非空桶保留并给出原因，需人工处理/,
      /退订与清理在 delete_option_results 中分开报告/,
      /清理失败时保留退款订单号 order_id 并以退出码 2 结束/,
      /oss:GetBucketInfo、oss:ListObjects、oss:ListObjectVersions、oss:ListMultipartUploads、oss:DeleteBucket/,
      /bss:RefundBatchRemainRefund 与 cr:ListInstance/,
    ],
  },
];

for (const page of instancePages) {
  test(`acr instance delete reference (${page.lang}) documents the opt-in OSS cleanup contract`, async () => {
    const content = await readFile(path.join(websiteDir, page.path), 'utf8');
    const {prose, blocks} = deleteBlocks(
      content,
      page.path,
      'ecctl acr instance delete <id> [flags]',
    );

    assert.ok(
      prose.startsWith(page.summary),
      `delete description must keep the short summary in ${page.path}`,
    );
    for (const pattern of page.prosePatterns) {
      assert.match(prose, pattern, `delete prose in ${page.path}`);
    }

    const apiTable = blocks.find((block) => block.startsWith(page.apiHeader));
    assert.ok(apiTable, `missing delete API table in ${page.path}`);
    assert.ok(
      apiTable.split('\n').some((line) => line.startsWith('| `RefundInstance` |')),
      `missing RefundInstance row in ${page.path}`,
    );
    assert.ok(
      apiTable.split('\n').some((line) => line.startsWith('| `ListInstance` |')),
      `missing ListInstance waiter row in ${page.path}`,
    );

    const parameterTable = blocks.find((block) =>
      block.startsWith(page.parameterHeader),
    );
    assert.ok(
      parameterTable,
      `missing delete parameter table in ${page.path}`,
    );
    const deleteOptionRow = parameterTable
      .split('\n')
      .find((line) => line.startsWith('| `--delete-option` |'));
    assert.ok(
      deleteOptionRow,
      `missing --delete-option parameter row in ${page.path}`,
    );
    assert.equal(
      deleteOptionRow,
      page.deleteOptionRow,
      `--delete-option parameter row must keep the exact opt-in cleanup wording in ${page.path}`,
    );
  });
}

const eventRulePages = [
  {
    lang: 'en',
    path: 'docs/reference/resources/acr/event-rule.md',
    summary: 'Delete the ACR rule only by default.',
    apiHeader: '| API | When called | Purpose |',
    parameterHeader: '| Parameter | Type | Required | Description |',
    cleanupRow:
      "| `--cleanup-eventbridge` | boolean |  | Also delete the verified EventBridge rule. Requires its original name and pre-update fingerprint. Incompatible with --no-wait and --force. Fingerprint verification and delete-by-name are not atomic: DeleteRule has no conditional-delete parameter, so a same-name replacement after the last check cannot be excluded. Use only this run's exclusive dedicated paired rule, with no concurrent edits, recreation, or name reuse (console, CLI, or automation) until joint cleanup is confirmed. |",
    prosePatterns: [
      /Use --cleanup-eventbridge with a verified snapshot to remove the paired rule too\./,
      /Joint cleanup verifies the fingerprint and then deletes the EventBridge rule by name/,
      /these are separate, non-atomic calls and the server offers no conditional delete/,
      /Only clean up this run's exclusive dedicated paired rule/,
      /with no concurrent edits, recreation, or name reuse \(console, CLI, or automation\) until joint cleanup is confirmed/,
    ],
  },
  {
    lang: 'zh-CN',
    path: `${zhReferenceDir}/event-rule.md`,
    summary: '默认仅删除 ACR 规则。',
    apiHeader: '| API | 调用时机 | 用途 |',
    parameterHeader: '| 参数 | 类型 | 必填 | 说明 |',
    cleanupRow:
      '| `--cleanup-eventbridge` | boolean |  | 同时清理经核验的 EventBridge 配对规则。须提供原名和更新前指纹，不能与 --no-wait 或 --force 合用。指纹核验与按名称删除并非原子操作：DeleteRule 没有条件删除参数，无法排除最后一次核验后的同名替换。仅限本轮独占的专用配对规则；联合清理确认前，不得通过控制台、CLI 或自动化并发编辑、重建或复用其名称。 |',
    prosePatterns: [
      /清理 EventBridge 配对规则须提供已核验的快照并显式指定 --cleanup-eventbridge。/,
      /联合清理先核验指纹再按名称删除 EventBridge 规则/,
      /两次调用并非原子操作，服务端没有条件删除保障/,
      /仅限清理本轮独占的专用配对规则/,
      /联合清理确认前，不得通过控制台、CLI 或自动化并发编辑、重建或复用其名称/,
    ],
  },
];

for (const page of eventRulePages) {
  test(`acr event-rule delete reference (${page.lang}) documents the non-atomic joint cleanup`, async () => {
    const content = await readFile(path.join(websiteDir, page.path), 'utf8');
    const {prose, blocks} = deleteBlocks(
      content,
      page.path,
      'ecctl acr event-rule delete <id> [flags]',
    );

    assert.ok(
      prose.startsWith(page.summary),
      `delete description must keep the short summary in ${page.path}`,
    );
    for (const pattern of page.prosePatterns) {
      assert.match(prose, pattern, `delete prose in ${page.path}`);
    }

    const apiTable = blocks.find((block) => block.startsWith(page.apiHeader));
    assert.ok(apiTable, `missing delete API table in ${page.path}`);
    assert.ok(
      apiTable
        .split('\n')
        .some((line) => line.startsWith('| `DeleteEventCenterRule` |')),
      `missing DeleteEventCenterRule row in ${page.path}`,
    );

    const parameterTable = blocks.find((block) =>
      block.startsWith(page.parameterHeader),
    );
    assert.ok(
      parameterTable,
      `missing delete parameter table in ${page.path}`,
    );
    const cleanupRow = parameterTable
      .split('\n')
      .find((line) => line.startsWith('| `--cleanup-eventbridge` |'));
    assert.ok(
      cleanupRow,
      `missing --cleanup-eventbridge parameter row in ${page.path}`,
    );
    assert.equal(
      cleanupRow,
      page.cleanupRow,
      `--cleanup-eventbridge parameter row must keep the exact non-atomic joint-cleanup wording in ${page.path}`,
    );
  });
}
