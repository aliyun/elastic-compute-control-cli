package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "ok.yaml", `
resource: vpc/vpc
needs: [vpc]
steps:
  - name: create
    run: ecctl vpc create --name x --cidr 10.0.0.0/16
    at: $.vpc
    expect:
      id: { type: string, prefix: vpc- }
      cidr: "10.0.0.0/16"
    capture:
      vpc_id: id
    teardown: ecctl vpc delete {{.vpc_id}}
`)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.Resource != "vpc/vpc" || len(s.Steps) != 1 {
		t.Fatalf("unexpected suite: %+v", s)
	}
	if s.Surface != SurfacePublic {
		t.Fatalf("surface = %q, want default %q", s.Surface, SurfacePublic)
	}
	if len(s.Steps[0].Expect) != 2 || s.Steps[0].Expect[0].Path != "id" {
		t.Fatalf("expect order/parse wrong: %+v", s.Steps[0].Expect)
	}
}

func TestLoadPollPolicy(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "poll.yaml", `
resource: acr/repository
steps:
  - name: absent
    run: ecctl acr repository get crr-1 --instance cri-1
    exit: 4
    poll:
      interval: 5s
      timeout: 60s
    expect:
      $.error.kind: { eq: not_found }
`)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	poll := s.Steps[0].Poll
	if poll == nil {
		t.Fatal("poll not parsed")
	}
	interval, timeout, err := poll.Durations()
	if err != nil {
		t.Fatalf("durations: %v", err)
	}
	if interval != 5*time.Second || timeout != 60*time.Second {
		t.Fatalf("durations = %s/%s, want 5s/60s", interval, timeout)
	}
}

func TestLoadWithoutPollKeepsNilPolicy(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "plain.yaml", `
resource: acr/repository
steps:
  - name: get
    run: ecctl acr repository get crr-1 --instance cri-1
`)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if s.Steps[0].Poll != nil {
		t.Fatalf("poll = %+v, want nil", s.Steps[0].Poll)
	}
}

func TestLoadPollTolerate(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "tolerate.yaml", `
resource: acr/build-record
steps:
  - name: read build logs
    run: ecctl acr repository build-record logs 01A2 --instance cri-1 --offset 0
    poll:
      interval: 5s
      timeout: 60s
      tolerate:
        - '$.pagination.page_size >= 1'
    expect:
      $.pagination.page_size: {type: integer}
    assert:
      - '$.pagination.page_size >= 1'
`)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	poll := s.Steps[0].Poll
	if poll == nil {
		t.Fatal("poll not parsed")
	}
	if len(poll.Tolerate) != 1 || poll.Tolerate[0] != "$.pagination.page_size >= 1" {
		t.Fatalf("tolerate = %+v, want the declared assert", poll.Tolerate)
	}
}

func TestLoadRejectsUnknownPollField(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "bad.yaml", `
resource: acr/repository
steps:
  - name: absent
    run: ecctl acr repository get crr-1 --instance cri-1
    poll:
      interval: 5s
      timeout: 60s
      retries: 3
`)
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "retries") {
		t.Fatalf("err = %v, want unknown poll field rejection", err)
	}
}

func TestPollDurationsValidation(t *testing.T) {
	tests := []struct {
		name     string
		interval string
		timeout  string
		wantErr  string
	}{
		{name: "valid", interval: "5s", timeout: "60s"},
		{name: "equal bounds", interval: "60s", timeout: "60s"},
		{name: "max timeout", interval: "1s", timeout: "300s"},
		{name: "bad interval", interval: "soon", timeout: "60s", wantErr: "poll.interval"},
		{name: "bad timeout", interval: "5s", timeout: "later", wantErr: "poll.timeout"},
		{name: "zero interval", interval: "0s", timeout: "60s", wantErr: "positive"},
		{name: "negative interval", interval: "-5s", timeout: "60s", wantErr: "positive"},
		{name: "interval above timeout", interval: "61s", timeout: "60s", wantErr: "must not exceed poll.timeout"},
		{name: "timeout above cap", interval: "5s", timeout: "301s", wantErr: "must not exceed 5m0s"},
		{name: "empty interval", interval: "", timeout: "60s", wantErr: "poll.interval"},
		{name: "empty timeout", interval: "5s", timeout: "", wantErr: "poll.timeout"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			poll := Poll{Interval: test.interval, Timeout: test.timeout}
			_, _, err := poll.Durations()
			if test.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, test.wantErr)
			}
		})
	}
}

func TestLoadParameterConstraints(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "constraints.yaml", `
resource: ecs/eni
requires_params: [ecs.instance_type, ecs.system_disk_category, ecs.data_disk_category]
parameter_constraints:
  ecs:
    min_eni_quantity: 2
    min_eni_private_ip_address_quantity: 6
    allowed_system_disk_categories: [cloud_essd, cloud_auto]
    allowed_data_disk_categories: [cloud_essd]
steps:
  - name: list
    run: ecctl ecs eni list
`)

	suite, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if suite.ParameterConstraints.ECS.MinENIQuantity != 2 {
		t.Fatalf("min ENI quantity = %d", suite.ParameterConstraints.ECS.MinENIQuantity)
	}
	if suite.ParameterConstraints.ECS.MinENIPrivateIPAddressQuantity != 6 {
		t.Fatalf("min ENI private IP quantity = %d", suite.ParameterConstraints.ECS.MinENIPrivateIPAddressQuantity)
	}
	if got := suite.ParameterConstraints.ECS.AllowedSystemDiskCategories; len(got) != 2 || got[0] != "cloud_essd" {
		t.Fatalf("allowed system disk categories = %#v", got)
	}
	if got := suite.ParameterConstraints.ECS.AllowedDataDiskCategories; len(got) != 1 || got[0] != "cloud_essd" {
		t.Fatalf("allowed data disk categories = %#v", got)
	}
}

func TestLoadRejectsInvalidParameterConstraints(t *testing.T) {
	dir := t.TempDir()
	for name, constraints := range map[string]string{
		"negative-eni":    "min_eni_quantity: -1",
		"negative-eni-ip": "min_eni_private_ip_address_quantity: -1",
		"empty-disk":      "allowed_system_disk_categories: [cloud_essd, '']",
		"duplicate":       "allowed_system_disk_categories: [cloud_essd, cloud_essd]",
		"empty-data":      "allowed_data_disk_categories: [cloud_essd, '']",
		"duplicate-data":  "allowed_data_disk_categories: [cloud_essd, cloud_essd]",
	} {
		t.Run(name, func(t *testing.T) {
			p := write(t, dir, name+".yaml", `
resource: ecs/eni
parameter_constraints:
  ecs:
    `+constraints+`
steps:
  - name: list
    run: ecctl ecs eni list
`)
			if _, err := Load(p); err == nil {
				t.Fatal("expected invalid parameter constraint error")
			}
		})
	}
}

func TestLoadRejectsUnknownSurface(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "bad-surface.yaml", `
surface: private
resource: vpc/vpc
steps:
  - name: list
    run: ecctl vpc list
`)
	if _, err := Load(p); err == nil {
		t.Fatal("expected error for unknown surface")
	}
}

func TestRejectUnknownMatcher(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "bad.yaml", `
resource: vpc/vpc
steps:
  - name: c
    run: ecctl vpc create
    expect:
      id: { startswith: vpc- }
`)
	if _, err := Load(p); err == nil {
		t.Fatal("expected error for unknown matcher")
	}
}

func TestRejectNonEcctlRun(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "bad.yaml", `
resource: vpc/vpc
steps:
  - name: c
    run: aliyun vpc CreateVpc
`)
	if _, err := Load(p); err == nil {
		t.Fatal("expected error for non-ecctl run")
	}
}

func TestLoadRegionPrerequisiteRequirements(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "image-copy.yaml", `
resource: ecs/image
requires_prerequisites: [test.primary]
region_requirements:
  destination:
    requires_prerequisites: [test.primary]
    distinct_from: primary
steps:
  - name: copy
    run: ecctl ecs image copy {{.prerequisites.test.primary.image_id}} --destination-region {{.regions.destination.id}}
    teardown: ecctl ecs image delete {{.image_id}}
    teardown_region: destination
`)

	suite, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := suite.RequiresPrerequisites; len(got) != 1 || got[0] != "test.primary" {
		t.Fatalf("primary prerequisites = %#v", got)
	}
	destination, ok := suite.RegionRequirements["destination"]
	if !ok {
		t.Fatalf("region requirements = %#v", suite.RegionRequirements)
	}
	if destination.DistinctFrom != "primary" || len(destination.RequiresPrerequisites) != 1 {
		t.Fatalf("destination requirement = %#v", destination)
	}
	if got := suite.Steps[0].TeardownRegion; got != "destination" {
		t.Fatalf("teardown region = %q", got)
	}
}

func TestLoadRejectsUnknownTeardownRegion(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "bad-region.yaml", `
resource: ecs/image
steps:
  - name: delete
    run: ecctl ecs image delete m-example
    teardown: ecctl ecs image delete m-example
    teardown_region: destination
`)

	if _, err := Load(p); err == nil {
		t.Fatal("expected unknown teardown region error")
	}
}

func TestLoadDAGStepDependencies(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "dag.yaml", `
resource: ecs/instance
execution: dag
steps:
  - name: create
    needs: [image]
    locks: ["instance:{{.run_id}}"]
    run: ecctl ecs instance create
    capture: { instance_id: $.instance.id }
  - name: get
    depends_on: [create]
    requires_prerequisites: [test.optional]
    run: ecctl ecs instance get {{.instance_id}}
`)

	suite, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if suite.Execution != ExecutionDAG {
		t.Fatalf("execution = %q, want %q", suite.Execution, ExecutionDAG)
	}
	if got := suite.Steps[1].DependsOn; len(got) != 1 || got[0] != "create" {
		t.Fatalf("depends_on = %#v", got)
	}
	if got := suite.Steps[0].Needs; len(got) != 1 || got[0] != "image" {
		t.Fatalf("needs = %#v", got)
	}
}

func TestLoadRejectsInvalidDAG(t *testing.T) {
	dir := t.TempDir()
	for name, test := range map[string]struct {
		body string
		want string
	}{
		"duplicate": {
			body: `
  - name: same
    run: ecctl ecs instance list
  - name: same
    run: ecctl ecs instance list
`,
			want: "duplicate step name",
		},
		"unknown": {
			body: `
  - name: get
    depends_on: [missing]
    run: ecctl ecs instance list
`,
			want: "unknown step",
		},
		"cycle": {
			body: `
  - name: first
    depends_on: [second]
    run: ecctl ecs instance list
  - name: second
    depends_on: [first]
    run: ecctl ecs instance list
`,
			want: "dependency cycle",
		},
		"empty-lock": {
			body: `
  - name: get
    locks: [" "]
    run: ecctl ecs instance list
`,
			want: "lock",
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := write(t, dir, name+".yaml", "resource: ecs/instance\nexecution: dag\nsteps:\n"+test.body)
			_, err := Load(p)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestLoadRejectsOperationDependenciesInSequentialSuite(t *testing.T) {
	dir := t.TempDir()
	for name, field := range map[string]string{
		"depends":      "depends_on: [before]",
		"needs":        "needs: [image]",
		"prerequisite": "requires_prerequisites: [test.optional]",
	} {
		t.Run(name, func(t *testing.T) {
			p := write(t, dir, name+".yaml", `
resource: ecs/instance
steps:
  - name: before
    run: ecctl ecs instance list
  - name: after
    `+field+`
    locks: [shared]
    run: ecctl ecs instance list
`)
			_, err := Load(p)
			if err == nil || !strings.Contains(err.Error(), "execution: dag") {
				t.Fatalf("error = %v, want execution: dag guidance", err)
			}
		})
	}
}
