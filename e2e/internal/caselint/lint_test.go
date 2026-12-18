package caselint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckAcceptsValidCaseSet(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))

	rep, err := Check(Options{
		CasesDir:     cases,
		InputsDir:    inputs,
		CoveragePath: coveragePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 || len(rep.Errors) != 0 {
		t.Fatalf("expected valid lint report, got %+v", rep)
	}
	if rep.Cases != 1 || rep.Steps != 2 {
		t.Fatalf("unexpected counts for %s: %+v", root, rep)
	}
}

func TestCheckPollSafetyBoundary(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "read-only get",
			body: `
resource: ecs/instance
steps:
  - name: absent
    run: ecctl ecs instance get i-1
    exit: 4
    poll:
      interval: 5s
      timeout: 60s
    expect:
      $.error.kind: { eq: not_found }
`,
		},
		{
			name: "read-only list",
			body: `
resource: ecs/instance
steps:
  - name: empty list
    run: ecctl ecs instance list
    poll:
      interval: 5s
      timeout: 60s
`,
		},
		{
			name: "read-only logs",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
    expect:
      $.logs: {type: array}
`,
		},
		{
			name: "logs with teardown forbidden",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    teardown: ecctl ecs instance delete i-1
    poll:
      interval: 5s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "tolerate declared assert",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.pagination.page_size >= 1'
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`,
		},
		{
			name: "tolerate keeps row count consistency checks non-tolerated",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.pagination.page_size >= 1'
    expect:
      $.logs: {type: array}
      $.pagination.page_size: {type: integer, ge: 0}
    assert:
      - 'len($.logs) >= $.pagination.page_size && len($.logs) <= $.pagination.page_size'
      - '$.pagination.page_size >= 1'
`,
		},
		{
			name: "tolerate covering row count consistency check",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.logs'
        - '$.pagination.page_size'
        - '$.pagination.page_size >= 1'
        - 'len($.logs) >= $.pagination.page_size && len($.logs) <= $.pagination.page_size'
    expect:
      $.logs: {type: array}
      $.pagination.page_size: {type: integer, ge: 0}
    assert:
      - 'len($.logs) >= $.pagination.page_size && len($.logs) <= $.pagination.page_size'
      - '$.pagination.page_size >= 1'
`,
			want: true,
		},
		{
			name: "tolerate declared expect path",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.pagination.page_size'
    expect:
      $.pagination.page_size: {type: integer, ge: 1}
      $.pagination.page: {type: integer}
`,
		},
		{
			name: "tolerate undeclared entry",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.other >= 1'
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`,
			want: true,
		},
		{
			name: "tolerate on expected failure exit",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    exit: 4
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.pagination.page_size >= 1'
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`,
			want: true,
		},
		{
			name: "tolerate covering every check",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.pagination.page_size'
        - '$.pagination.page_size >= 1'
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`,
			want: true,
		},
		{
			name: "tolerate template entry",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '{{.check}} >= 1'
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`,
			want: true,
		},
		{
			name: "tolerate empty entry",
			body: `
resource: ecs/instance
steps:
  - name: read logs
    run: ecctl ecs instance logs i-1
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - ''
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`,
			want: true,
		},
		{
			name: "mutation delete",
			body: `
resource: ecs/instance
steps:
  - name: delete
    run: ecctl ecs instance delete i-1
    poll:
      interval: 5s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "mutation create",
			body: `
resource: ecs/instance
steps:
  - name: create
    run: ecctl ecs instance create --type t --tag ecctl-e2e=1 --tag run-id={{.run_id}}
    teardown: ecctl ecs instance delete i-1
    poll:
      interval: 5s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "raw call",
			body: `
resource: ecs/instance
steps:
  - name: call
    run: ecctl call ecs DescribeInstances
    poll:
      interval: 5s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "local action",
			body: `
resource: ecs/instance
steps:
  - name: extract
    local:
      action: extract-tar-gzip
      source: bundle.tar.gz
      destination: out
    poll:
      interval: 5s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "teardown forbidden",
			body: `
resource: ecs/instance
steps:
  - name: get with teardown
    run: ecctl ecs instance get i-1
    teardown: ecctl ecs instance delete i-1
    poll:
      interval: 5s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "invalid duration",
			body: `
resource: ecs/instance
steps:
  - name: absent
    run: ecctl ecs instance get i-1
    poll:
      interval: soon
      timeout: 60s
`,
			want: true,
		},
		{
			name: "interval above timeout",
			body: `
resource: ecs/instance
steps:
  - name: absent
    run: ecctl ecs instance get i-1
    poll:
      interval: 61s
      timeout: 60s
`,
			want: true,
		},
		{
			name: "timeout above cap",
			body: `
resource: ecs/instance
steps:
  - name: absent
    run: ecctl ecs instance get i-1
    poll:
      interval: 5s
      timeout: 301s
`,
			want: true,
		},
		{
			name: "zero interval",
			body: `
resource: ecs/instance
steps:
  - name: absent
    run: ecctl ecs instance get i-1
    poll:
      interval: 0s
      timeout: 60s
`,
			want: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, cases, inputs, coveragePath := writeLintFixture(t, test.body, validCoverageYAML("cases/ecs/instance.yaml"))
			rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
			if err != nil {
				t.Fatal(err)
			}
			if got := hasLintCode(rep, "invalid_poll"); got != test.want {
				t.Fatalf("invalid_poll = %v, want %v; errors: %+v", got, test.want, rep.Errors)
			}
		})
	}
}

func TestCheckRejectsMultipleCasesForOneResource(t *testing.T) {
	_, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))
	mustWrite(t, filepath.Join(cases, "ecs", "instance-readonly.yaml"), `
resource: ecs/instance
steps:
  - name: list
    run: ecctl ecs instance list
`)

	rep, err := Check(Options{
		CasesDir:     cases,
		InputsDir:    inputs,
		CoveragePath: coveragePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "duplicate_resource_case") {
		t.Fatalf("expected duplicate_resource_case, got %+v", rep.Errors)
	}
	if !hasLintCode(rep, "readonly_case_name") {
		t.Fatalf("expected readonly_case_name, got %+v", rep.Errors)
	}
}

func TestCheckAcceptsNestedParentResourceCommand(t *testing.T) {
	root := t.TempDir()
	cases := filepath.Join(root, "cases")
	inputs := filepath.Join(root, "fixtures", "inputs")
	coveragePath := filepath.Join(root, "coverage.yaml")
	mustMkdir(t, filepath.Join(cases, "ack"))
	mustMkdir(t, inputs)
	mustWrite(t, filepath.Join(cases, "ack", "check-item.yaml"), `
resource: ack/check-item
steps:
  - name: list check items
    run: ecctl ack diagnosis check-item list --cluster c --type node
`)
	mustWrite(t, coveragePath, `
version: 3
resources:
  ack:
    check-item:
      operations:
        list:
          status: offline
          case: cases/ack/check-item.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)
	rep, err := Check(Options{
		CasesDir:     cases,
		InputsDir:    inputs,
		CoveragePath: coveragePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 || len(rep.Errors) != 0 {
		t.Fatalf("expected nested parent command to lint, got %+v", rep)
	}
}

func TestCheckAllowsUntaggableResourceCreates(t *testing.T) {
	_, cases, inputs, coveragePath := writeLintFixture(t, `
resource: rg/role
steps:
  - name: create role
    run: ecctl rg role create --name role --assume-role-policy-document '{"Version":"1"}'
    teardown: ecctl rg role delete role
`, `
version: 3
resources:
  rg:
    role:
      operations:
        create:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)

	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 || len(rep.Errors) != 0 {
		t.Fatalf("expected untaggable role create to lint, got %+v", rep.Errors)
	}
}

func TestCheckAllowsUntaggableNestedPolicyVersionCreate(t *testing.T) {
	root := t.TempDir()
	cases := filepath.Join(root, "cases")
	inputs := filepath.Join(root, "fixtures", "inputs")
	coveragePath := filepath.Join(root, "coverage.yaml")
	mustMkdir(t, filepath.Join(cases, "rg"))
	mustMkdir(t, inputs)
	mustWrite(t, filepath.Join(cases, "rg", "version-lifecycle.yaml"), `
resource: rg/version
steps:
  - name: create
    run: ecctl rg policy version create --policy-name owned --policy-document '{}'
    teardown: ecctl rg policy version delete v2 --policy-name owned
`)
	mustWrite(t, coveragePath, `
version: 3
resources:
  rg:
    version:
      operations:
        create:
          status: offline
          case: cases/rg/version-lifecycle.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)

	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 || len(rep.Errors) != 0 {
		t.Fatalf("expected untaggable nested policy version create to lint, got %+v", rep.Errors)
	}
}

func TestCheckAllowsReviewedCreateSafetyAlternatives(t *testing.T) {
	tests := []struct {
		name     string
		caseBody string
		resource string
	}{
		{
			name: "FCSandbox Team has no tag input and uses an explicit finalizer",
			caseBody: `
resource: sandbox/team
steps:
  - name: create
    run: ecctl sandbox team create --name {{.resource_prefix}}-team
    at: $.team
    capture:
      team_id: id
    teardown: ecctl sandbox team delete {{.team_id}}
`,
			resource: "sandbox/team",
		},
		{
			name: "ack kubeconfig has an immediate revoke finalizer",
			caseBody: `
resource: ack/kubeconfig
steps:
  - name: create
    run: ecctl ack kubeconfig create --cluster c
    teardown: ecctl ack kubeconfig revoke --cluster c
  - name: revoke
    run: ecctl ack kubeconfig revoke --cluster c
`,
			resource: "ack/kubeconfig",
		},
		{
			name: "ack nodepool create has no tag input",
			caseBody: `
resource: ack/nodepool
steps:
  - name: create
    run: ecctl ack nodepool create --cluster c --name pool
    capture:
      nodepool_id: id
    teardown: ecctl ack nodepool delete {{.nodepool_id}} --cluster c
`,
			resource: "ack/nodepool",
		},
		{
			name: "ack template create has no e2e tag input",
			caseBody: `
resource: ack/template
steps:
  - name: create
    run: ecctl ack template create --name t --content '{}'
    capture:
      template_id: id
    teardown: ecctl ack template delete {{.template_id}}
`,
			resource: "ack/template",
		},
		{
			name: "E2B sandbox uses metadata instead of Alibaba Cloud resource tags",
			caseBody: `
resource: sandbox/sandbox
steps:
  - name: create
    run: ecctl sandbox create --template base --metadata '{"run-id":"{{.run_id}}"}'
    capture:
      sandbox_id: id
    teardown: ecctl sandbox delete {{.sandbox_id}}
`,
			resource: "sandbox/sandbox",
		},
		{
			name: "E2B template tags are build labels rather than sweeper key value tags",
			caseBody: `
resource: sandbox/template
steps:
  - name: create
    run: ecctl sandbox template create --name t --from-image e2bdev/base:ubuntu
    capture:
      template_id: id
    teardown: ecctl sandbox template delete {{.template_id}}
`,
			resource: "sandbox/template",
		},
		{
			name: "FC template cache has no tag input and has an explicit finalizer",
			caseBody: `
resource: sandbox/template-cache
steps:
  - name: create
    run: ecctl sandbox template-cache create --template-id tpl-1 --team-id team-1
    teardown: ecctl sandbox template-cache delete tpl-1 --team-id team-1
`,
			resource: "sandbox/template-cache",
		},
		{
			name: "ack diagnosis is owned by the disposable cluster fixture",
			caseBody: `
resource: ack/diagnosis
needs:
  - ack_diagnosis_node
steps:
  - name: create
    run: ecctl ack diagnosis create --cluster c --type service --target '{"namespace":"kube-system","name":"kubelet"}'
`,
			resource: "ack/diagnosis",
		},
		{
			name: "ack addon is untaggable and explicitly uninstalled",
			caseBody: `
resource: ack/addon
steps:
  - name: create
    run: ecctl ack addon create gatekeeper --cluster c --version v1
    teardown: ecctl ack addon delete gatekeeper --cluster c
`,
			resource: "ack/addon",
		},
		{
			name: "acr sync task has no delete API and expires with its run-scoped repositories",
			caseBody: `
resource: acr/sync-task
steps:
  - name: create
    run: ecctl acr sync-task create --instance cri-src --repository crr-src --tag tag-a --rule crsr-rule
`,
			resource: "acr/sync-task",
		},
		{
			name: "ack check is immutable cluster-owned history",
			caseBody: `
resource: ack/check
steps:
  - name: create
    run: ecctl ack check create --cluster c --type ClusterUpgrade
`,
			resource: "ack/check",
		},
		{
			name: "ack report is immutable cluster-owned history",
			caseBody: `
resource: ack/report
steps:
  - name: create
    run: ecctl ack inspect report create --cluster c
`,
			resource: "ack/report",
		},
		{
			name: "ack vulnerability scan is immutable cluster-owned history",
			caseBody: `
resource: ack/vuls
steps:
  - name: create
    run: ecctl ack vuls create --cluster c
`,
			resource: "ack/vuls",
		},
		{
			name: "lingjun network test is immutable task history",
			caseBody: `
resource: lingjun/net-test
steps:
  - name: create
    run: ecctl lingjun net-test create --type DelayTest --nodes n1 --nodes n2
`,
			resource: "lingjun/net-test",
		},
		{
			name: "tag policy has no tag input and explicit teardown",
			caseBody: `
resource: tag/policy
steps:
  - name: create
    run: ecctl tag policy create --name p --content '{}'
    capture:
      policy_id: id
    teardown: ecctl tag policy delete {{.policy_id}}
`,
			resource: "tag/policy",
		},
		{
			name: "ack trigger has no tag input",
			caseBody: `
resource: ack/trigger
steps:
  - name: create
    run: ecctl ack trigger create --cluster c --project default/p
    capture:
      trigger_id: id
    teardown: ecctl ack trigger delete {{.trigger_id}} --cluster c
`,
			resource: "ack/trigger",
		},
		{
			name: "ack auto repair policy has no tag input",
			caseBody: `
resource: ack/auto-repair-policy
steps:
  - name: create
    run: ecctl ack auto-repair-policy create --cluster c --nodepool p
    teardown: ecctl ack auto-repair-policy delete --cluster c --nodepool p
`,
			resource: "ack/auto-repair-policy",
		},
		{
			name: "lingjun node group has no tag input",
			caseBody: `
resource: lingjun/node-group
steps:
  - name: create
    run: ecctl lingjun node-group create --cluster c --name n
    capture:
      node_group_id: id
    teardown: ecctl lingjun node-group delete {{.node_group_id}}
`,
			resource: "lingjun/node-group",
		},
		{
			name: "resource group service linked role has no tag input",
			caseBody: `
resource: rg/service-linked-role
steps:
  - name: create
    run: ecctl rg service-linked-role create --service-name service --custom-suffix suffix
    capture:
      role_name: id
    teardown: ecctl rg service-linked-role delete {{.role_name}}
`,
			resource: "rg/service-linked-role",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			product, resource, ok := strings.Cut(tt.resource, "/")
			if !ok {
				t.Fatalf("invalid resource fixture %q", tt.resource)
			}
			_, cases, inputs, coveragePath := writeLintFixture(t, tt.caseBody, `
version: 3
resources:
  `+product+`:
    `+resource+`:
      operations:
        create:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)
			opts := Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath}
			if tt.resource == "ack/diagnosis" {
				stackPath := filepath.Join(filepath.Dir(cases), "fixtures", "stack.yaml")
				mustWrite(t, stackPath, `
provision:
  - id: ack_diagnosis_node
    resource: ack/node
    run: ecctl ack node add --cluster c --instances i
`)
				opts.StackFile = stackPath
			}
			rep, err := Check(opts)
			if err != nil {
				t.Fatal(err)
			}
			if rep.Invalid != 0 {
				t.Fatalf("reviewed create safety alternative should lint: %+v", rep.Errors)
			}
		})
	}
}

func TestCheckAcceptsRunnerBaseVariables(t *testing.T) {
	_, cases, inputs, coveragePath := writeLintFixture(t, `
resource: ecs/instance
steps:
  - name: get
    run: ecctl ecs instance get {{.region}}-{{.zone}}
`, `
version: 3
resources:
  ecs:
    instance:
      operations:
        get:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)

	rep, err := Check(Options{
		CasesDir:     cases,
		InputsDir:    inputs,
		CoveragePath: coveragePath,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 || len(rep.Errors) != 0 {
		t.Fatalf("expected runner base variables to lint, got %+v", rep)
	}
}

func TestCheckAcceptsDeclaredRegionalPrerequisiteReferences(t *testing.T) {
	_, cases, inputs, coveragePath := writeLintFixture(t, `
resource: ecs/instance
requires_prerequisites: [test.optional]
region_requirements:
  destination:
    requires_prerequisites: [test.destination]
    distinct_from: primary
steps:
  - name: get
    run: ecctl ecs instance get {{.prerequisites.test.optional.instance_id}} --destination-region {{.regions.destination.id}} --token {{.regions.destination.prerequisites.test.destination.token}}
`, `
version: 3
resources:
  ecs:
    instance:
      operations:
        get:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)

	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 {
		t.Fatalf("declared regional prerequisites should lint: %+v", rep.Errors)
	}
}

func TestCheckRejectsUndeclaredPrerequisiteTemplateReference(t *testing.T) {
	_, cases, inputs, coveragePath := writeLintFixture(t, `
resource: ecs/instance
steps:
  - name: get
    run: ecctl ecs instance get {{.prerequisites.test.optional.instance_id}}
`, `
version: 3
resources:
  ecs:
    instance:
      operations:
        get:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)

	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "missing_prerequisite_requirement") {
		t.Fatalf("expected missing_prerequisite_requirement, got %+v", rep.Errors)
	}
}

func TestCheckRejectsUndeclaredGlobalTemplateReference(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t, `
resource: ecs/instance
steps:
  - name: get
    run: ecctl ecs instance get {{.global.regions.primary}}
`, `
version: 3
resources:
  ecs:
    instance:
      operations:
        get:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)
	global := filepath.Join(root, "global.yaml")
	mustWrite(t, global, `
values:
  regions.primary:
    value: cn-hangzhou
`)

	rep, err := Check(Options{
		CasesDir:      cases,
		InputsDir:     inputs,
		CoveragePath:  coveragePath,
		GlobalFixture: global,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "missing_global_requirement") {
		t.Fatalf("expected missing_global_requirement, got %+v", rep.Errors)
	}
}

func TestCheckRejectsUndeclaredParameterTemplateReference(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t, `
resource: ecs/instance
steps:
  - name: get
    run: ecctl ecs instance get {{.params.ecs.instance_type}}
`, `
version: 3
resources:
  ecs:
    instance:
      operations:
        get:
          status: offline
          case: cases/ecs/instance.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)
	policy := filepath.Join(root, "parameter-policy.yaml")
	mustWrite(t, policy, `
ecs:
  cores: [1]
  image_family: acs:alibaba_cloud_linux_3_2104_lts_x64
`)

	rep, err := Check(Options{
		CasesDir:        cases,
		InputsDir:       inputs,
		CoveragePath:    coveragePath,
		ParameterPolicy: policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "missing_parameter_requirement") {
		t.Fatalf("expected missing_parameter_requirement, got %+v", rep.Errors)
	}
}

func TestCheckRejectsUnsupportedStackParameter(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))
	stack := filepath.Join(root, "stack.yaml")
	mustWrite(t, stack, `
provision:
  - id: image
    requires_params: [ecs.not_supported]
    run: ecctl call ecs DescribeImages
`)
	policy := filepath.Join(root, "parameter-policy.yaml")
	mustWrite(t, policy, `
ecs:
  cores: [1]
  image_family: acs:alibaba_cloud_linux_3_2104_lts_x64
`)
	rep, err := Check(Options{
		CasesDir:        cases,
		InputsDir:       inputs,
		CoveragePath:    coveragePath,
		StackFile:       stack,
		ParameterPolicy: policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "unknown_parameter_requirement") {
		t.Fatalf("expected unknown_parameter_requirement, got %+v", rep.Errors)
	}
}

func TestCheckRejectsPolicyMissingSelectedParameterCandidates(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t,
		strings.Replace(validCaseYAML(), "resource: ecs/instance", "resource: ecs/instance\nrequires_params: [ecs.instance_type]", 1),
		validCoverageYAML("cases/ecs/instance.yaml"),
	)
	policy := filepath.Join(root, "parameter-policy.yaml")
	mustWrite(t, policy, "ecs: {}\n")
	_, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, ParameterPolicy: policy})
	if err == nil || !strings.Contains(err.Error(), "non-empty cores") {
		t.Fatalf("error = %v, want requirement-specific policy failure", err)
	}
}

func TestCheckRejectsStackTemplateWithoutParameterRequirement(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))
	stack := filepath.Join(root, "stack.yaml")
	mustWrite(t, stack, `
provision:
  - id: vpc
    run: ecctl vpc create --name {{.params.ecs.zone}}
`)
	policy := filepath.Join(root, "parameter-policy.yaml")
	mustWrite(t, policy, `
ecs:
  cores: [1]
  image_family: acs:alibaba_cloud_linux_3_2104_lts_x64
`)
	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, StackFile: stack, ParameterPolicy: policy})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "missing_parameter_requirement") {
		t.Fatalf("expected stack missing_parameter_requirement, got %+v", rep.Errors)
	}
}

func TestCheckRejectsUnknownStackNeed(t *testing.T) {
	root, cases, inputs, coveragePath := writeLintFixture(t,
		strings.Replace(validCaseYAML(), "resource: ecs/instance", "resource: ecs/instance\nneeds: [image]", 1),
		validCoverageYAML("cases/ecs/instance.yaml"),
	)
	stack := filepath.Join(root, "stack.yaml")
	mustWrite(t, stack, `
provision:
  - id: vpc
    run: ecctl vpc create
    capture: { vpc: id }
`)

	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, StackFile: stack})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "unknown_stack_need") {
		t.Fatalf("expected unknown_stack_need, got %+v", rep.Errors)
	}
}

func TestCheckRejectsStackCaptureOutsideDeclaredNeeds(t *testing.T) {
	caseBody := strings.Replace(validCaseYAML(), "resource: ecs/instance", "resource: ecs/instance\nneeds: [vpc]", 1)
	caseBody = strings.Replace(caseBody, "ecctl ecs instance get {{.instance_id}}", "ecctl ecs instance get {{.instance_id}} --sg {{.stack.security_group}}", 1)
	root, cases, inputs, coveragePath := writeLintFixture(t, caseBody, validCoverageYAML("cases/ecs/instance.yaml"))
	stack := filepath.Join(root, "stack.yaml")
	mustWrite(t, stack, `
provision:
  - id: vpc
    run: ecctl vpc create
    capture: { vpc: id }
  - id: security_group
    needs: [vpc]
    run: ecctl ecs sg create
    capture: { security_group: id }
`)

	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, StackFile: stack})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(rep, "missing_stack_need") {
		t.Fatalf("expected missing_stack_need, got %+v", rep.Errors)
	}
}

func TestCheckRejectsAmbiguousStackContract(t *testing.T) {
	tests := []struct {
		name  string
		stack string
		code  string
	}{
		{
			name: "duplicate node id",
			stack: `
provision:
  - { id: vpc, run: ecctl vpc create }
  - { id: vpc, run: ecctl vpc create }
`,
			code: "duplicate_stack_id",
		},
		{
			name: "duplicate capture provider",
			stack: `
provision:
  - id: vpc
    run: ecctl vpc create
    capture: { shared: id }
  - id: image
    run: ecctl call ecs DescribeImages
    capture: { shared: ImageId }
`,
			code: "duplicate_stack_capture",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))
			stack := filepath.Join(root, "stack.yaml")
			mustWrite(t, stack, tt.stack)
			rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, StackFile: stack})
			if err != nil {
				t.Fatal(err)
			}
			if !hasLintCode(rep, tt.code) {
				t.Fatalf("expected %s, got %+v", tt.code, rep.Errors)
			}
		})
	}
}

func TestCheckRejectsInvalidStackWait(t *testing.T) {
	tests := []struct {
		name string
		wait string
	}{
		{
			name: "missing target value",
			wait: `run: ecctl call cr GetPrivateLinkEndpointService
      at: $.response
      field: Status
      interval: 15s
      timeout: 12m`,
		},
		{
			name: "bad interval",
			wait: `run: ecctl call cr GetPrivateLinkEndpointService
      at: $.response
      field: Status
      equals: RUNNING
      interval: soon
      timeout: 12m`,
		},
		{
			name: "timeout above cap",
			wait: `run: ecctl call cr GetPrivateLinkEndpointService
      at: $.response
      field: Status
      equals: RUNNING
      interval: 15s
      timeout: 20m`,
		},
		{
			name: "interval above timeout",
			wait: `run: ecctl call cr GetPrivateLinkEndpointService
      at: $.response
      field: Status
      equals: RUNNING
      interval: 2m
      timeout: 1m`,
		},
		{
			name: "raw mutation",
			wait: `run: ecctl call cr CreatePrivateLinkEndpointService --request '{"InstanceId":"cri-a"}'
      at: $.response
      field: Status
      equals: RUNNING
      interval: 15s
      timeout: 12m`,
		},
		{
			name: "resource delete",
			wait: `run: ecctl ecs instance delete {{.stack.instance_id}}
      at: $.instance
      field: status
      equals: Deleted
      interval: 15s
      timeout: 12m`,
		},
		{
			name: "non-ecctl command",
			wait: `run: aliyun cr GetPrivateLinkEndpointService
      at: $.response
      field: Status
      equals: RUNNING
      interval: 15s
      timeout: 12m`,
		},
		{
			name: "raw call without api",
			wait: `run: ecctl call cr
      at: $.response
      field: Status
      equals: RUNNING
      interval: 15s
      timeout: 12m`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))
			stack := filepath.Join(root, "stack.yaml")
			mustWrite(t, stack, `
provision:
  - id: service
    resource: cr/privatelink-endpoint-service
    run: ecctl call cr CreatePrivateLinkEndpointService
    wait:
      `+tt.wait+`
`)
			rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, StackFile: stack})
			if err != nil {
				t.Fatal(err)
			}
			if !hasLintCode(rep, "invalid_stack_wait") {
				t.Fatalf("expected invalid_stack_wait, got %+v", rep.Errors)
			}
		})
	}
}

func TestCheckAcceptsReadOnlyStackWait(t *testing.T) {
	for _, probe := range []string{
		`ecctl call cr GetPrivateLinkEndpointService --request '{"InstanceId":"{{.stack.instance_id}}"}' --region cn-beijing --output=json`,
		`ecctl ecs instance get {{.stack.instance_id}} --output=json`,
		`ecctl ecs instance list --output=json`,
	} {
		root, cases, inputs, coveragePath := writeLintFixture(t, validCaseYAML(), validCoverageYAML("cases/ecs/instance.yaml"))
		stack := filepath.Join(root, "stack.yaml")
		mustWrite(t, stack, `
provision:
  - id: service
    resource: cr/privatelink-endpoint-service
    run: ecctl call cr CreatePrivateLinkEndpointService
    capture: { instance_id: InstanceId }
    wait:
      run: `+probe+`
      at: $.response
      field: Status
      equals: RUNNING
      interval: 15s
      timeout: 12m
`)
		rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath, StackFile: stack})
		if err != nil {
			t.Fatal(err)
		}
		if hasLintCode(rep, "invalid_stack_wait") {
			t.Fatalf("read-only probe %q rejected: %+v", probe, rep.Errors)
		}
	}
}

func TestCheckRejectsStaticCaseProblems(t *testing.T) {
	tests := []struct {
		name     string
		caseBody string
		coverage string
		code     string
	}{
		{
			name:     "missing input key",
			caseBody: replace(validCaseYAML(), "{{.inputs.type}}", "{{.inputs.size}}"),
			coverage: validCoverageYAML("cases/ecs/instance.yaml"),
			code:     "missing_input",
		},
		{
			name: "undefined capture",
			caseBody: `
resource: ecs/instance
steps:
  - name: get
    run: ecctl ecs instance get {{.instance_id}}
`,
			coverage: validCoverageYAML("cases/ecs/instance.yaml"),
			code:     "undefined_var",
		},
		{
			name:     "coverage case missing",
			caseBody: validCaseYAML(),
			coverage: validCoverageYAML("cases/ecs/missing.yaml"),
			code:     "coverage_case_missing",
		},
		{
			name: "create missing e2e tags",
			caseBody: `
resource: ecs/instance
steps:
  - name: create
    run: ecctl ecs instance create --type {{.inputs.type}}
    capture:
      instance_id: id
    teardown: ecctl ecs instance delete {{.instance_id}}
`,
			coverage: validCoverageYAML("cases/ecs/instance.yaml"),
			code:     "missing_run_tag",
		},
		{
			name: "duplicate capture",
			caseBody: `
resource: ecs/instance
steps:
  - name: create
    run: ecctl ecs instance create --type {{.inputs.type}} --tag ecctl-e2e=1 --tag run-id={{.run_id}}
    capture:
      instance_id: id
    teardown: ecctl ecs instance delete {{.instance_id}}
  - name: get
    run: ecctl ecs instance get {{.instance_id}}
    capture:
      instance_id: id
`,
			coverage: validCoverageYAML("cases/ecs/instance.yaml"),
			code:     "duplicate_capture",
		},
		{
			name: "create missing teardown",
			caseBody: `
resource: ecs/instance
steps:
  - name: create
    run: ecctl ecs instance create --type {{.inputs.type}} --tag ecctl-e2e=1 --tag run-id={{.run_id}}
    capture:
      instance_id: id
`,
			coverage: validCoverageYAML("cases/ecs/instance.yaml"),
			code:     "missing_teardown",
		},
		{
			name:     "coverage operation missing",
			caseBody: validCaseYAML(),
			coverage: validCoverageWithMissingOperation("cases/ecs/instance.yaml"),
			code:     "coverage_operation_missing",
		},
		{
			name: "invalid command shape",
			caseBody: `
resource: ecs/instance
steps:
  - name: create
    run: ecctl ecs disk create --tag ecctl-e2e=1 --tag run-id={{.run_id}}
    capture:
      disk_id: id
    teardown: ecctl ecs disk delete {{.disk_id}}
`,
			coverage: validCoverageYAML("cases/ecs/instance.yaml"),
			code:     "invalid_command_shape",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cases, inputs, coveragePath := writeLintFixture(t, tt.caseBody, tt.coverage)
			rep, err := Check(Options{
				CasesDir:     cases,
				InputsDir:    inputs,
				CoveragePath: coveragePath,
			})
			if err != nil {
				t.Fatal(err)
			}
			if !hasLintCode(rep, tt.code) {
				t.Fatalf("expected %q, got %+v", tt.code, rep.Errors)
			}
		})
	}
}

func TestCheckAllowsExpectedFailureCreateWithoutTeardown(t *testing.T) {
	caseBody := `
resource: ecs/instance
steps:
  - name: create rejected
    run: ecctl ecs instance create --type {{.inputs.type}}
    exit: 1
    expect:
      $.error.kind: { eq: client }
`
	_, cases, inputs, coveragePath := writeLintFixture(t, caseBody, validCoverageYAML("cases/ecs/instance.yaml"))
	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	if hasLintCode(rep, "missing_teardown") || hasLintCode(rep, "missing_run_tag") {
		t.Fatalf("expected-failure create must not require teardown or tags, got %+v", rep.Errors)
	}
}

func writeLintFixture(t *testing.T, caseBody, coverage string) (root, cases, inputs, coveragePath string) {
	t.Helper()
	root = t.TempDir()
	cases = filepath.Join(root, "cases")
	inputs = filepath.Join(root, "fixtures", "inputs")
	coveragePath = filepath.Join(root, "coverage.yaml")
	mustMkdir(t, filepath.Join(cases, "ecs"))
	mustMkdir(t, inputs)
	mustWrite(t, filepath.Join(cases, "ecs", "instance.yaml"), caseBody)
	mustWrite(t, filepath.Join(inputs, "ecs-instance.yaml"), "type: ecs.g6.large\n")
	mustWrite(t, coveragePath, coverage)
	return root, cases, inputs, coveragePath
}

func validCaseYAML() string {
	return `
resource: ecs/instance
steps:
  - name: create
    run: ecctl ecs instance create --type {{.inputs.type}} --tag ecctl-e2e=1 --tag run-id={{.run_id}}
    capture:
      instance_id: id
    teardown: ecctl ecs instance delete {{.instance_id}}
  - name: get
    run: ecctl ecs instance get {{.instance_id}}
    expect:
      id: { eq: "{{.instance_id}}" }
`
}

func validCoverageYAML(casePath string) string {
	return `
version: 3
resources:
  ecs:
    instance:
      operations:
        create:
          status: offline
          case: ` + casePath + `
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
        get:
          status: offline
          case: ` + casePath + `
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`
}

func validCoverageWithMissingOperation(casePath string) string {
	return `
version: 3
resources:
  ecs:
    instance:
      operations:
        delete:
          status: offline
          case: ` + casePath + `
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`
}

func replace(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}

func TestCheckDAGRestrictsCapturesAndStackNeedsToOperationAncestors(t *testing.T) {
	root := t.TempDir()
	cases := filepath.Join(root, "cases")
	mustMkdir(t, cases)
	mustWrite(t, filepath.Join(cases, "dag.yaml"), `
resource: ecs/region
execution: dag
steps:
  - name: producer
    needs: [fixture_a]
    run: ecctl ecs region list
    capture: { captured_id: "$.regions[0].id" }
  - name: sibling
    needs: [fixture_a]
    run: ecctl ecs region list --filter id={{.captured_id}} --filter fixture={{.stack.fixture_b}}
    locks: ["region:{{.captured_id}}"]
`)
	stack := filepath.Join(root, "stack.yaml")
	mustWrite(t, stack, `
provision:
  - id: fixture_a
    resource: ecs/region
    mode: lookup
    run: ecctl ecs region list
    capture: { fixture_a: "$.regions[0].id" }
  - id: fixture_b
    resource: ecs/region
    mode: lookup
    run: ecctl ecs region list
    capture: { fixture_b: "$.regions[0].id" }
`)
	report, err := Check(Options{CasesDir: cases, InputsDir: filepath.Join(root, "inputs"), StackFile: stack})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(report, "undefined_var") {
		t.Fatalf("errors = %#v, want sibling capture rejection", report.Errors)
	}
	if !hasLintCode(report, "missing_stack_need") {
		t.Fatalf("errors = %#v, want step fixture closure rejection", report.Errors)
	}
}

func hasLintCode(rep *Report, code string) bool {
	for _, err := range rep.Errors {
		if err.Code == code {
			return true
		}
	}
	return false
}

func TestCheckRejectsProviderTemplateCleanupInDAG(t *testing.T) {
	root := t.TempDir()
	cases := filepath.Join(root, "cases")
	mustMkdir(t, cases)
	mustWrite(t, filepath.Join(cases, "dag.yaml"), `
resource: sandbox/api-key
execution: dag
cleanup_provider_templates: true
steps:
  - name: create
    run: ecctl sandbox api-key list
`)
	report, err := Check(Options{CasesDir: cases, InputsDir: filepath.Join(root, "inputs")})
	if err != nil {
		t.Fatal(err)
	}
	if !hasLintCode(report, "invalid_provider_template_cleanup") {
		t.Fatalf("errors = %#v, want DAG provider-template cleanup rejection", report.Errors)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
