// Pure rendering helpers for the per-product example pages.
//
// The pages mirror `ecctl examples` output verbatim; gen-examples.mjs feeds
// these helpers with the CLI's JSON payloads so the docs never drift from the
// commands the CLI actually prints.

export function examplesFrontMatter(fields) {
  return [
    '---',
    'generated: true',
    'generated_by: "website/scripts/gen-examples.mjs"',
    'generated_command: "make build && npm --prefix website run gen:examples"',
    ...fields,
    '---',
  ].join('\n');
}

export function resourceCommandPath(product, resource) {
  const parts = [product];
  if (resource.parent) parts.push(resource.parent);
  if (resource.parent || resource.name !== product) parts.push(resource.name);
  return parts.join(' ');
}

export function orderResources(product, resources) {
  if (product !== 'ecs') return [...resources];
  const first = resources.filter((r) => !r.parent && r.name === 'instance');
  const rest = resources.filter((r) => r.parent || r.name !== 'instance');
  return [...first, ...rest];
}

function bashBlock(examples) {
  if (!Array.isArray(examples) || examples.length === 0) {
    throw new Error('examples must be a non-empty array');
  }
  const lines = examples.map((example) => {
    const line = String(example).trim();
    if (!line) throw new Error('example lines must not be empty');
    if (line.includes('```')) throw new Error('example lines must not contain code fences');
    return line;
  });
  return '```bash\n' + lines.join('\n') + '\n```';
}

export function resourceExamplesSection(product, resource, description, examples) {
  const blocks = [`## ${resourceCommandPath(product, resource)}`];
  if (description) blocks.push(description);
  blocks.push(bashBlock(examples));
  return blocks.join('\n\n');
}

export function examplesPage(product, productExamples, resources, t) {
  const blocks = [
    examplesFrontMatter([
      `title: ${t.title(product.name)}`,
      `sidebar_label: ${product.name.toUpperCase()}`,
      `description: ${JSON.stringify(product.description || product.name)}`,
    ]),
    `# ${t.title(product.name)}`,
  ];
  if (product.description) blocks.push(product.description);
  blocks.push(t.intro);
  blocks.push(t.productExamples(product.name));
  blocks.push(bashBlock(productExamples));
  for (const entry of resources) {
    blocks.push(
      resourceExamplesSection(product.name, entry.resource, entry.description, entry.examples),
    );
  }
  return blocks.join('\n\n') + '\n';
}
