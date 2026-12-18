// Package caselint validates cross-file invariants for E2E cases without
// contacting Alibaba Cloud.
package caselint

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
	"text/template/parse"
	"time"

	"github.com/google/shlex"
	"gopkg.in/yaml.v3"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/coverage"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/fixtureconfig"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalfile"
	paramspkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/params"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/vars"
)

type Options struct {
	CasesDir        string
	InputsDir       string
	CoveragePath    string
	StackFile       string
	GlobalFixture   string
	ParameterPolicy string
}

type Report struct {
	Cases   int               `json:"cases"`
	Steps   int               `json:"steps"`
	Invalid int               `json:"invalid"`
	Errors  []ValidationError `json:"errors"`
}

type ValidationError struct {
	Path    string `json:"path,omitempty"`
	Step    string `json:"step,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type templateRef struct {
	Root string
	Path []string
}

type commandInfo struct {
	Positionals []string
	Call        bool
	Valid       bool
}

type stackContract struct {
	Tags      map[string]string `yaml:"tags"`
	Provision []stackStep       `yaml:"provision"`
}

type stackStep struct {
	ID                    string            `yaml:"id"`
	Resource              string            `yaml:"resource"`
	Mode                  string            `yaml:"mode"`
	Lifetime              string            `yaml:"lifetime"`
	Needs                 []string          `yaml:"needs"`
	RequiresParams        []string          `yaml:"requires_params"`
	RequiresPrerequisites []string          `yaml:"requires_prerequisites"`
	Run                   string            `yaml:"run"`
	At                    string            `yaml:"at"`
	Capture               map[string]string `yaml:"capture"`
	Wait                  *stackWait        `yaml:"wait"`
	Teardown              string            `yaml:"teardown"`
}

type stackWait struct {
	Run      string `yaml:"run"`
	At       string `yaml:"at"`
	Field    string `yaml:"field"`
	Equals   string `yaml:"equals"`
	Interval string `yaml:"interval"`
	Timeout  string `yaml:"timeout"`
}

type stackIndex struct {
	byID            map[string]stackStep
	captureProvider map[string]string
}

func Check(opts Options) (*Report, error) {
	rep := &Report{}
	suites, err := scenario.LoadDir(opts.CasesDir)
	if err != nil {
		return nil, err
	}
	resources, err := loadCoverageResources(opts.CoveragePath)
	if err != nil {
		return nil, err
	}
	if len(resources) == 0 {
		resources = suiteResources(suites)
	}
	checkUniqueSuiteResources(rep, suites)
	stack, err := loadStackContract(opts.StackFile)
	if err != nil {
		return nil, err
	}
	stackResources := indexStack(rep, opts.StackFile, stack, resources)
	needsGlobal := suitesRequireGlobal(suites)
	needsParams := suitesRequireParams(suites) || stackRequiresParams(stack)
	var global *fixtureconfig.Config
	if opts.GlobalFixture != "" && needsGlobal {
		global, err = fixtureconfig.Load(opts.GlobalFixture)
		if err != nil {
			return nil, err
		}
	}
	var parameterPolicy *paramspkg.Policy
	if opts.ParameterPolicy != "" && needsParams {
		loaded, err := paramspkg.LoadPolicy(opts.ParameterPolicy)
		if err != nil {
			return nil, err
		}
		if err := loaded.ValidateFor(parameterRequirements(suites, stack)); err != nil {
			return nil, fmt.Errorf("validate parameter policy: %w", err)
		}
		parameterPolicy = &loaded
	}
	for _, suite := range suites {
		rep.Cases++
		rep.Steps += len(suite.Steps)
		checkSuite(rep, suite, opts.InputsDir, resources, global, parameterPolicy, stackResources)
	}
	checkStackRequirements(rep, opts.StackFile, stack, parameterPolicy)
	if opts.CoveragePath != "" {
		if err := checkCoverageCases(rep, suites, opts); err != nil {
			return nil, err
		}
	}
	rep.Invalid = len(rep.Errors)
	return rep, nil
}

func checkUniqueSuiteResources(rep *Report, suites []*scenario.Suite) {
	seen := map[string]string{}
	for _, suite := range suites {
		name := strings.ToLower(filepath.Base(suite.Path))
		if strings.Contains(name, "readonly") || strings.Contains(name, "read-only") || strings.Contains(name, "read_only") {
			rep.add(
				suite.Path,
				"",
				"readonly_case_name",
				"case names must use the resource lifecycle identity and must not encode readonly",
			)
		}
		if previous, exists := seen[suite.Resource]; exists {
			rep.add(
				suite.Path,
				"",
				"duplicate_resource_case",
				fmt.Sprintf("resource %q must have exactly one lifecycle case; already declared by %s", suite.Resource, previous),
			)
			continue
		}
		seen[suite.Resource] = suite.Path
	}
}

func indexStack(rep *Report, path string, stack stackContract, resources map[string]bool) stackIndex {
	index := stackIndex{byID: map[string]stackStep{}, captureProvider: map[string]string{}}
	for _, step := range stack.Provision {
		if step.ID == "" {
			rep.add(path, "(stack)", "missing_stack_id", "stack provision step is missing id")
			continue
		}
		if _, exists := index.byID[step.ID]; exists {
			rep.add(path, step.ID, "duplicate_stack_id", fmt.Sprintf("stack provision id %q is declared more than once", step.ID))
			continue
		}
		if strings.TrimSpace(step.Resource) == "" {
			rep.add(path, step.ID, "missing_stack_resource", "stack provision step must declare canonical resource metadata")
		} else if parts := strings.Split(step.Resource, "/"); len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			rep.add(path, step.ID, "invalid_stack_resource", fmt.Sprintf("stack resource %q must be product/resource", step.Resource))
		}
		switch step.Mode {
		case "", "create", "lookup":
		default:
			rep.add(path, step.ID, "invalid_stack_mode", fmt.Sprintf("stack mode %q must be create or lookup", step.Mode))
		}
		switch step.Lifetime {
		case "", "execution", "run":
		default:
			rep.add(path, step.ID, "invalid_stack_lifetime", fmt.Sprintf("stack lifetime %q must be execution or run", step.Lifetime))
		}
		checkStackWait(rep, path, step, resources)
		index.byID[step.ID] = step
		for capture := range step.Capture {
			if previous, exists := index.captureProvider[capture]; exists {
				rep.add(path, step.ID, "duplicate_stack_capture", fmt.Sprintf("stack capture %q is provided by both %q and %q", capture, previous, step.ID))
				continue
			}
			index.captureProvider[capture] = step.ID
		}
	}

	for _, step := range index.byID {
		for _, dependency := range step.Needs {
			parent, exists := index.byID[dependency]
			if !exists {
				rep.add(path, step.ID, "unknown_stack_dependency", fmt.Sprintf("stack node %q depends on unknown node %q", step.ID, dependency))
				continue
			}
			if step.Lifetime == "run" && parent.Lifetime != "run" {
				rep.add(path, step.ID, "invalid_stack_lifetime_dependency", fmt.Sprintf("run lifetime stack node %q depends on execution lifetime node %q", step.ID, dependency))
			}
		}
	}
	state := map[string]int{}
	var visit func(string)
	visit = func(id string) {
		switch state[id] {
		case 2:
			return
		case 1:
			rep.add(path, id, "stack_dependency_cycle", fmt.Sprintf("stack dependency cycle at %q", id))
			return
		}
		state[id] = 1
		for _, dependency := range index.byID[id].Needs {
			if _, exists := index.byID[dependency]; exists {
				visit(dependency)
			}
		}
		state[id] = 2
	}
	for id := range index.byID {
		visit(id)
	}
	return index
}

func (index stackIndex) capturesFor(needs []string) map[string]bool {
	selected := map[string]bool{}
	var selectNode func(string)
	selectNode = func(id string) {
		if selected[id] {
			return
		}
		step, exists := index.byID[id]
		if !exists {
			return
		}
		selected[id] = true
		for _, dependency := range step.Needs {
			selectNode(dependency)
		}
	}
	for _, need := range needs {
		selectNode(need)
	}
	captures := map[string]bool{}
	for id := range selected {
		for capture := range index.byID[id].Capture {
			captures[capture] = true
		}
	}
	return captures
}

func (index stackIndex) prerequisitesFor(needs []string) map[string]bool {
	selected := map[string]bool{}
	var selectNode func(string)
	selectNode = func(id string) {
		if selected[id] {
			return
		}
		step, exists := index.byID[id]
		if !exists {
			return
		}
		selected[id] = true
		for _, dependency := range step.Needs {
			selectNode(dependency)
		}
	}
	for _, need := range needs {
		selectNode(need)
	}
	prerequisites := map[string]bool{}
	for id := range selected {
		for _, requirement := range index.byID[id].RequiresPrerequisites {
			prerequisites[requirement] = true
		}
	}
	return prerequisites
}

func loadStackContract(path string) (stackContract, error) {
	if path == "" {
		return stackContract{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return stackContract{}, err
	}
	var contract stackContract
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&contract); err != nil {
		return stackContract{}, fmt.Errorf("%s: %w", path, err)
	}
	return contract, nil
}

func checkStackRequirements(rep *Report, path string, stack stackContract, policy *paramspkg.Policy) {
	defined := map[string]bool{"run_name": true, "run_id": true, "resource_prefix": true, "oss_export_prefix": true, "oss_bucket_name": true, "work_dir": true, "time": true, "region": true, "regions": true, "zone": true, "global": true, "params": true, "prerequisites": true, "stack": true}
	for _, step := range stack.Provision {
		for _, command := range []string{step.Run, step.Teardown} {
			volumeAction, volumeErr := journalcmd.VolumeCommandAction(command)
			mutatesVolume := false
			switch volumeAction {
			case "", "get", "show", "describe", "list", "ls":
			default:
				mutatesVolume = true
			}
			if journalcmd.RawVolumeMutationCandidate(command) || volumeErr != nil || mutatesVolume {
				rep.add(path, step.ID, "unsupported_volume_stack_mutation", "Volume shared-stack mutations are unsupported; use an owned case lifecycle")
			}
		}
		declaredParams := make(map[string]bool, len(step.RequiresParams))
		for _, key := range step.RequiresParams {
			declaredParams[key] = true
			if policy == nil {
				rep.add(path, step.ID, "missing_parameter_policy", "stack node declares dynamic parameters but no parameter policy was supplied")
			} else if !policy.Supports(key) {
				rep.add(path, step.ID, "unknown_parameter_requirement", fmt.Sprintf("parameter policy does not support %q", key))
			}
		}
		declaredPrerequisites := make(map[string]bool, len(step.RequiresPrerequisites))
		for _, key := range step.RequiresPrerequisites {
			declaredPrerequisites[key] = true
		}
		checkStackTemplateRefs(rep, path, step.ID, "run", step.Run, defined, map[string]bool{}, nil, declaredParams, policy, declaredPrerequisites)
		for name := range step.Capture {
			defined[name] = true
		}
		if step.Wait != nil {
			checkStackTemplateRefs(rep, path, step.ID, "wait.run", step.Wait.Run, defined, map[string]bool{}, nil, declaredParams, policy, declaredPrerequisites)
		}
		checkStackTemplateRefs(rep, path, step.ID, "teardown", step.Teardown, defined, map[string]bool{}, nil, declaredParams, policy, declaredPrerequisites)
	}
}

// checkStackWait enforces the fixture readiness safety boundary: a bounded
// read-only probe (raw Get/List/Describe/Query call or resource get/list) with
// an explicit target field/value, never a retried mutation.
func checkStackWait(rep *Report, path string, step stackStep, resources map[string]bool) {
	w := step.Wait
	if w == nil {
		return
	}
	if strings.TrimSpace(w.Field) == "" || strings.TrimSpace(w.Equals) == "" {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait requires field and equals")
	}
	interval, err := time.ParseDuration(strings.TrimSpace(w.Interval))
	if err != nil || interval <= 0 {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.interval must be a positive duration")
	}
	timeout, err := time.ParseDuration(strings.TrimSpace(w.Timeout))
	if err != nil || timeout <= 0 {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.timeout must be a positive duration")
	} else if timeout > 15*time.Minute {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.timeout must not exceed 15m0s")
	}
	if err == nil && interval > timeout {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.interval must not exceed wait.timeout")
	}
	toks, err := shlex.Split(w.Run)
	if err != nil || len(toks) == 0 || toks[0] != "ecctl" {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.run must be an ecctl command")
		return
	}
	var positionals []string
	for _, tok := range toks[1:] {
		if strings.HasPrefix(tok, "-") {
			break
		}
		positionals = append(positionals, tok)
	}
	if len(positionals) > 0 && positionals[0] == "call" {
		if len(positionals) < 3 {
			rep.add(path, step.ID, "invalid_stack_wait", "stack wait.run must name a raw API")
			return
		}
		api := positionals[2]
		for _, prefix := range []string{"Get", "List", "Describe", "Query"} {
			if strings.HasPrefix(api, prefix) {
				return
			}
		}
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.run must be a read-only Get/List/Describe/Query API")
		return
	}
	resource, verb := commandResourceVerb(positionals, resources)
	if resource == "" || verb != "get" && verb != "list" {
		rep.add(path, step.ID, "invalid_stack_wait", "stack wait.run must be a read-only get/list command")
	}
}

func stackRequiresParams(stack stackContract) bool {
	for _, step := range stack.Provision {
		if len(step.RequiresParams) > 0 {
			return true
		}
	}
	return false
}

func parameterRequirements(suites []*scenario.Suite, stack stackContract) []string {
	seen := map[string]bool{}
	var requirements []string
	appendKeys := func(keys []string) {
		for _, key := range keys {
			if !seen[key] {
				seen[key] = true
				requirements = append(requirements, key)
			}
		}
	}
	for _, suite := range suites {
		appendKeys(suite.RequiresParams)
	}
	for _, step := range stack.Provision {
		appendKeys(step.RequiresParams)
	}
	return requirements
}

func checkStackTemplateRefs(rep *Report, path, step, field, text string, defined, declaredGlobal map[string]bool, global *fixtureconfig.Config, declaredParams map[string]bool, policy *paramspkg.Policy, declaredPrerequisites map[string]bool) {
	if strings.TrimSpace(text) == "" || !strings.Contains(text, "{{") {
		return
	}
	refs, err := templateRefs(text)
	if err != nil {
		rep.add(path, step, "template_parse", fmt.Sprintf("%s: %v", field, err))
		return
	}
	for _, ref := range refs {
		switch ref.Root {
		case "run_name", "run_id", "resource_prefix", "oss_export_prefix", "oss_bucket_name", "work_dir", "time", "region", "regions", "zone", "stack":
			continue
		case "prerequisites":
			checkPrerequisiteRef(rep, path, step, field, ref.Path, 1, declaredPrerequisites)
		case "global", "params":
			if len(ref.Path) < 2 {
				rep.add(path, step, "invalid_"+map[string]string{"global": "global", "params": "parameter"}[ref.Root]+"_reference", fmt.Sprintf("%s references .%s without a key", field, ref.Root))
				continue
			}
			key := strings.Join(ref.Path[1:], ".")
			declared := declaredGlobal
			codeMissing := "missing_global_requirement"
			unknown := "unknown_global_requirement"
			if ref.Root == "params" {
				declared = declaredParams
				codeMissing = "missing_parameter_requirement"
				unknown = "unknown_parameter_requirement"
			}
			if !declared[key] {
				rep.add(path, step, codeMissing, fmt.Sprintf("%s references %s key %q without stack requirement", field, ref.Root, key))
				continue
			}
			if ref.Root == "global" && global != nil && !global.Has(key) {
				rep.add(path, step, unknown, fmt.Sprintf("global fixture does not declare %q", key))
			}
			if ref.Root == "params" && policy != nil && !policy.Supports(key) {
				rep.add(path, step, unknown, fmt.Sprintf("parameter policy does not support %q", key))
			}
		default:
			if !defined[ref.Root] {
				rep.add(path, step, "undefined_stack_var", fmt.Sprintf("%s references %q before it is captured", field, ref.Root))
			}
		}
	}
}

func suitesRequireGlobal(suites []*scenario.Suite) bool {
	for _, suite := range suites {
		if len(suite.RequiresGlobal) > 0 {
			return true
		}
	}
	return false
}

func suitesRequireParams(suites []*scenario.Suite) bool {
	for _, suite := range suites {
		if len(suite.RequiresParams) > 0 {
			return true
		}
	}
	return false
}

func checkSuite(rep *Report, suite *scenario.Suite, inputsDir string, resources map[string]bool, global *fixtureconfig.Config, parameterPolicy *paramspkg.Policy, stack stackIndex) {
	inputs, err := loadInputKeys(inputsDir, suite.Resource)
	if err != nil {
		rep.add(suite.Path, "", "invalid_inputs", err.Error())
		return
	}
	if suite.CleanupProviderTemplates && suite.Execution == scenario.ExecutionDAG {
		rep.add(suite.Path, "", "invalid_provider_template_cleanup", "cleanup_provider_templates requires a sequential lifecycle")
	}
	if err := suite.ValidateSandboxE2B(); err != nil {
		rep.add(suite.Path, "", "invalid_sandbox_e2b", err.Error())
	}
	declaredGlobal := map[string]bool{}
	for _, key := range suite.RequiresGlobal {
		declaredGlobal[key] = true
		if global == nil {
			rep.add(suite.Path, "", "missing_global_fixture", "case declares global requirements but no global fixture was supplied")
			continue
		}
		if !global.Has(key) {
			rep.add(suite.Path, "", "unknown_global_requirement", fmt.Sprintf("global fixture does not declare %q", key))
		}
	}
	declaredParams := map[string]bool{}
	for _, key := range suite.RequiresParams {
		declaredParams[key] = true
		if parameterPolicy == nil {
			rep.add(suite.Path, "", "missing_parameter_policy", "case declares dynamic parameters but no parameter policy was supplied")
			continue
		}
		if !parameterPolicy.Supports(key) {
			rep.add(suite.Path, "", "unknown_parameter_requirement", fmt.Sprintf("parameter policy does not support %q", key))
		}
	}
	for _, need := range suite.Needs {
		if _, exists := stack.byID[need]; !exists {
			rep.add(suite.Path, "", "unknown_stack_need", fmt.Sprintf("case needs unknown stack node %q", need))
		}
	}
	for _, step := range suite.Steps {
		for _, need := range step.Needs {
			if _, exists := stack.byID[need]; !exists {
				rep.add(suite.Path, step.Name, "unknown_stack_need", fmt.Sprintf("step needs unknown stack node %q", need))
			}
		}
	}
	captureProvider := map[string]string{}
	for _, step := range suite.Steps {
		for name := range step.Capture {
			if previous := captureProvider[name]; previous != "" {
				// The serial Quota lifecycle switches the active owned Team ID
				// between its two children, then restores the first for cleanup.
				if !(suite.Resource == "sandbox/quota" && suite.Serial && name == "team_id" &&
					filepath.Base(suite.Path) == "quota-lifecycle.yaml") {
					rep.add(suite.Path, step.Name, "duplicate_capture", fmt.Sprintf("capture %q is already defined by %q", name, previous))
					continue
				}
			}
			captureProvider[name] = step.Name
		}
	}
	defined := map[string]bool{}
	quotaLifecycle := false
	for _, step := range suite.Steps {
		info := parseCommand(step.Run)
		resource, verb := commandResourceVerb(info.Positionals, nil)
		quotaLifecycle = quotaLifecycle || info.Valid && resource == "sandbox/quota" && verb == "update"
	}
	for _, st := range suite.Steps {
		stepDefined := defined
		effectiveNeeds := append([]string(nil), suite.Needs...)
		if suite.Execution == scenario.ExecutionDAG {
			stepDefined = map[string]bool{}
			for _, ancestor := range dagAncestors(suite, st.Name) {
				for name, provider := range captureProvider {
					if provider == ancestor {
						stepDefined[name] = true
					}
				}
				effectiveNeeds = append(effectiveNeeds, suite.Steps[stepIndex(suite, ancestor)].Needs...)
			}
		}
		effectiveNeeds = append(effectiveNeeds, st.Needs...)
		if suite.Resource == "sandbox/team" || suite.Resource == "sandbox/template-cache" || suite.Resource == "sandbox/quota" || suite.Resource == "sandbox/volume" || suite.Resource == "sandbox/api-key" || suite.SandboxE2B || quotaLifecycle {
			stepDefined["team_name"] = true
			stepDefined["team_owner"] = true
		}
		stackCaptures := stack.capturesFor(effectiveNeeds)
		primaryPrerequisites := stack.prerequisitesFor(effectiveNeeds)
		for _, requirement := range suite.RequiresPrerequisites {
			primaryPrerequisites[requirement] = true
		}
		for _, requirement := range st.RequiresPrerequisites {
			primaryPrerequisites[requirement] = true
		}
		regionPrerequisites := map[string]map[string]bool{"primary": primaryPrerequisites}
		for role, requirement := range suite.RegionRequirements {
			declared := map[string]bool{}
			for _, name := range requirement.RequiresPrerequisites {
				declared[name] = true
			}
			regionPrerequisites[role] = declared
		}
		info := checkCommandShape(rep, suite, st, resources)
		resource, verb := commandResourceVerb(info.Positionals, resources)
		if st.Poll != nil {
			checkPollPolicy(rep, suite, st, info, verb)
		}
		checkTemplateRefs(rep, suite.Path, st.Name, "run", st.Run, inputs, stepDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
		if st.Local != nil {
			checkTemplateRefs(rep, suite.Path, st.Name, "local.source", st.Local.Source, inputs, stepDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
			checkTemplateRefs(rep, suite.Path, st.Name, "local.destination", st.Local.Destination, inputs, stepDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
		}
		for _, lock := range st.Locks {
			checkTemplateRefs(rep, suite.Path, st.Name, "lock", lock, inputs, stepDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
		}
		if info.Valid && !info.Call && (verb == "create" || resource == "sandbox/volume" && verb == "new") {
			expectedFailure := st.Exit != nil && *st.Exit != 0
			if !expectedFailure {
				checkCreateTags(rep, suite.Path, st.Name, resource, st.Run)
				if strings.TrimSpace(st.Teardown) == "" && !allowsFixtureOwnedCreate(suite, resource) {
					rep.add(suite.Path, st.Name, "missing_teardown", "create command requires teardown")
				}
			}
		}
		if resource == "sandbox/volume" && (verb == "create" || verb == "new") {
			stepDefined["volume_name"] = true
		}
		for _, pm := range st.Expect {
			for _, text := range matcherStrings(pm.Matcher) {
				checkTemplateRefs(rep, suite.Path, st.Name, "expect", text, inputs, stepDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
			}
		}
		for _, assert := range st.Assert {
			checkTemplateRefs(rep, suite.Path, st.Name, "assert", assert, inputs, stepDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
		}
		teardownDefined := cloneSet(stepDefined)
		for name := range st.Capture {
			teardownDefined[name] = true
		}
		if info.Valid && !info.Call && resource == "sandbox/team" && verb == "create" {
			// Protected Team creation supplies the verified ID before rendering
			// its teardown, including after lost-response recovery.
			teardownDefined["team_id"] = true
		}
		checkTemplateRefs(rep, suite.Path, st.Name, "teardown", st.Teardown, inputs, teardownDefined, declaredGlobal, global, declaredParams, parameterPolicy, stackCaptures, regionPrerequisites)
		if suite.Execution != scenario.ExecutionDAG {
			for name := range st.Capture {
				defined[name] = true
			}
		}
	}
}

func stepIndex(suite *scenario.Suite, name string) int {
	for index, step := range suite.Steps {
		if step.Name == name {
			return index
		}
	}
	return -1
}

func dagAncestors(suite *scenario.Suite, name string) []string {
	index := stepIndex(suite, name)
	if index < 0 {
		return nil
	}
	seen := map[string]bool{}
	ordered := make([]string, 0)
	var visit func(string)
	visit = func(current string) {
		currentIndex := stepIndex(suite, current)
		if currentIndex < 0 {
			return
		}
		for _, dependency := range suite.Steps[currentIndex].DependsOn {
			visit(dependency)
			if !seen[dependency] {
				seen[dependency] = true
				ordered = append(ordered, dependency)
			}
		}
	}
	visit(name)
	return ordered
}

func checkCoverageCases(rep *Report, suites []*scenario.Suite, opts Options) error {
	reg, err := coverage.LoadRegistryFile(opts.CoveragePath)
	if err != nil {
		return err
	}
	if err := coverage.ValidateExclusionFields(reg); err != nil {
		return err
	}
	resources := map[string]bool{}
	for productName, product := range reg.Resources {
		for resourceName := range product {
			resources[productName+"/"+resourceName] = true
		}
	}
	excluded := coverage.ExcludedResources(reg)
	for resource := range excluded {
		resources[resource] = true
	}
	for _, suite := range suites {
		if excluded[suite.Resource] {
			rep.add(suite.Path, "", "excluded_primary_resource", fmt.Sprintf("resource %s is excluded from automated E2E and must not be the primary resource of a case", suite.Resource))
		}
		for _, resource := range suite.Covers {
			if excluded[resource] {
				rep.add(suite.Path, "", "excluded_primary_resource", fmt.Sprintf("resource %s is excluded from automated E2E and must not be covered as a primary resource", resource))
			}
		}
	}
	caseCapabilities := map[string]map[coverage.Capability]bool{}
	for _, suite := range suites {
		resolved := normalizePath(suite.Path, "")
		caseCapabilities[resolved] = map[coverage.Capability]bool{}
		for _, st := range suite.Steps {
			info := parseCommand(st.Run)
			if !info.Valid || info.Call {
				continue
			}
			resource, operation := commandResourceVerb(info.Positionals, resources)
			if resource != "" && operation != "" {
				caseCapabilities[resolved][coverage.Capability{Resource: resource, Verb: operation}] = true
			}
		}
	}
	for _, productName := range sortedCoverageProducts(reg) {
		product := reg.Resources[productName]
		for _, resourceName := range sortedCoverageResources(product) {
			resource := product[resourceName]
			resourceKey := productName + "/" + resourceName
			for _, opName := range sortedCoverageOps(resource) {
				op := resource.Operations[opName]
				resolved := normalizePath(op.Case, filepath.Dir(opts.CasesDir))
				capabilities, loaded := caseCapabilities[resolved]
				if !loaded {
					rep.add(opts.CoveragePath, resourceKey+"/"+opName, "coverage_case_missing", fmt.Sprintf("case %s is not loaded from cases directory", op.Case))
					continue
				}
				capability := coverage.Capability{Resource: resourceKey, Verb: opName}
				if !capabilities[capability] {
					rep.add(opts.CoveragePath, resourceKey+"/"+opName, "coverage_operation_missing", fmt.Sprintf("case %s does not run %s %s", op.Case, resourceKey, opName))
				}
			}
		}
	}
	return nil
}

func checkTemplateRefs(rep *Report, path, step, field, text string, inputs, defined, declaredGlobal map[string]bool, global *fixtureconfig.Config, declaredParams map[string]bool, parameterPolicy *paramspkg.Policy, stackCaptures map[string]bool, regionPrerequisites map[string]map[string]bool) {
	if !strings.Contains(text, "{{") {
		return
	}
	refs, err := templateRefs(text)
	if err != nil {
		rep.add(path, step, "template_parse", fmt.Sprintf("%s: %v", field, err))
		return
	}
	for _, ref := range refs {
		switch ref.Root {
		case "run_name", "run_id", "resource_prefix", "oss_export_prefix", "oss_bucket_name", "work_dir", "time", "region", "zone":
			continue
		case "prerequisites":
			checkPrerequisiteRef(rep, path, step, field, ref.Path, 1, regionPrerequisites["primary"])
		case "regions":
			if len(ref.Path) < 3 {
				rep.add(path, step, "invalid_region_reference", fmt.Sprintf("%s references .regions without a role field", field))
				continue
			}
			role := ref.Path[1]
			declared, exists := regionPrerequisites[role]
			if !exists {
				rep.add(path, step, "unknown_region_role", fmt.Sprintf("%s references undeclared region role %q", field, role))
				continue
			}
			if ref.Path[2] == "id" && len(ref.Path) == 3 {
				continue
			}
			if ref.Path[2] != "prerequisites" {
				rep.add(path, step, "invalid_region_reference", fmt.Sprintf("%s references unsupported region field %q", field, strings.Join(ref.Path, ".")))
				continue
			}
			checkPrerequisiteRef(rep, path, step, field, ref.Path, 3, declared)
		case "stack":
			if len(ref.Path) < 2 {
				rep.add(path, step, "invalid_stack_reference", fmt.Sprintf("%s references .stack without a capture", field))
				continue
			}
			capture := ref.Path[1]
			if !stackCaptures[capture] {
				rep.add(path, step, "missing_stack_need", fmt.Sprintf("%s references stack capture %q outside the case needs closure", field, capture))
			}
		case "inputs":
			if len(ref.Path) < 2 || !inputs[ref.Path[1]] {
				rep.add(path, step, "missing_input", fmt.Sprintf("%s references missing input %q", field, strings.Join(ref.Path, ".")))
			}
		case "global":
			if len(ref.Path) < 2 {
				rep.add(path, step, "invalid_global_reference", fmt.Sprintf("%s references .global without a key", field))
				continue
			}
			key := strings.Join(ref.Path[1:], ".")
			if !declaredGlobal[key] {
				rep.add(path, step, "missing_global_requirement", fmt.Sprintf("%s references global key %q without requires_global", field, key))
				continue
			}
			if global != nil && !global.Has(key) {
				rep.add(path, step, "unknown_global_requirement", fmt.Sprintf("global fixture does not declare %q", key))
			}
		case "params":
			if len(ref.Path) < 2 {
				rep.add(path, step, "invalid_parameter_reference", fmt.Sprintf("%s references .params without a key", field))
				continue
			}
			key := strings.Join(ref.Path[1:], ".")
			if !declaredParams[key] {
				rep.add(path, step, "missing_parameter_requirement", fmt.Sprintf("%s references parameter %q without requires_params", field, key))
				continue
			}
			if parameterPolicy != nil && !parameterPolicy.Supports(key) {
				rep.add(path, step, "unknown_parameter_requirement", fmt.Sprintf("parameter policy does not support %q", key))
			}
		default:
			if !defined[ref.Root] {
				rep.add(path, step, "undefined_var", fmt.Sprintf("%s references %q before it is captured", field, ref.Root))
			}
		}
	}
}

func checkPrerequisiteRef(rep *Report, path, step, field string, refPath []string, offset int, declared map[string]bool) {
	if len(refPath) < offset+3 {
		rep.add(path, step, "invalid_prerequisite_reference", fmt.Sprintf("%s references prerequisite without bundle and field", field))
		return
	}
	bundle := refPath[offset] + "." + refPath[offset+1]
	if !declared[bundle] {
		rep.add(path, step, "missing_prerequisite_requirement", fmt.Sprintf("%s references prerequisite bundle %q without requires_prerequisites", field, bundle))
	}
}

func checkCreateTags(rep *Report, path, step, resource, run string) {
	// These resources do not expose E2E tag fields in their APIs. They are
	// still cleaned through the case journal and declared non-sweepable, so
	// requiring sweep tags here would reject valid, untaggable resources.
	if resource == "rg/role" ||
		resource == "acr/namespace" ||
		resource == "acr/chart" ||
		resource == "acr/custom-domain" ||
		resource == "acr/privatelink-endpoint" ||
		resource == "acr/rule" ||
		resource == "acr/artifact-build-rule" ||
		resource == "acr/instance" ||
		resource == "acr/privatelink-endpoint-service" ||
		resource == "acr/build-record" ||
		resource == "acr/artifact-subscription-task" ||
		resource == "acr/sync-task" ||
		resource == "rg/policy" ||
		resource == "rg/version" ||
		resource == "rg/service-linked-role" ||
		resource == "acr/repository" ||
		resource == "tag/associated-resource-rule" ||
		resource == "tag/policy" ||
		resource == "ack/addon" ||
		resource == "ack/auto-repair-policy" ||
		resource == "ack/check" ||
		resource == "ack/diagnosis" ||
		resource == "ack/instance" ||
		resource == "ack/inspect" ||
		resource == "ack/kubeconfig" ||
		resource == "ack/nodepool" ||
		resource == "ack/policy" ||
		resource == "ack/report" ||
		resource == "ack/template" ||
		resource == "ack/trigger" ||
		resource == "ack/vuls" ||
		resource == "agentrun/template" ||
		resource == "agentrun/sandbox" ||
		resource == "sandbox/team" ||
		resource == "sandbox/template" ||
		resource == "sandbox/template-cache" ||
		resource == "sandbox/quota" ||
		resource == "sandbox/volume" ||
		resource == "sandbox/sandbox" ||
		resource == "sandbox/api-key" ||
		resource == "lingjun/net-test" ||
		resource == "lingjun/node-group" {
		return
	}
	tags := commandTags(run)
	if !tags["ecctl-e2e=1"] || !tags["run-id={{.run_id}}"] {
		rep.add(path, step, "missing_run_tag", "create command requires --tag ecctl-e2e=1 and --tag run-id={{.run_id}}")
	}
}

func allowsFixtureOwnedCreate(suite *scenario.Suite, resource string) bool {
	switch resource {
	case "acr/sync-task":
		// cr/2018-12-01 exposes no delete operation for a sync task record. The
		// run-scoped source/target repositories and instances own its lifetime.
		return true
	case "ack/check", "ack/report", "ack/vuls", "lingjun/net-test", "acr/artifact-subscription-task":
		// These APIs create immutable task/report history and expose no delete
		// operation. The disposable cluster/node fixture owns their lifetime.
		return true
	case "acr/build-record":
		// Build records expose no delete API; the run-scoped repository owns
		// their lifetime and its teardown removes them with the repository.
		return true
	case "acr/artifact-build-rule":
		// The API family exposes no delete operation and deleting the repository
		// does not remove the rule; the run-scoped dedicated instance owns the
		// rule's lifetime and is released on teardown.
		return true
	case "ack/diagnosis":
		for _, need := range suite.Needs {
			if need == "ack_diagnosis_node" {
				return true
			}
		}
	}
	return false
}

func checkCommandShape(rep *Report, suite *scenario.Suite, st scenario.Step, resources map[string]bool) commandInfo {
	if st.Local != nil {
		return commandInfo{}
	}
	if journalcmd.RawQuotaMutationCandidate(st.Run) {
		rep.add(suite.Path, st.Name, "unsupported_raw_quota_mutation", "raw FCSandbox Quota mutation is unsupported in E2E cases")
		return commandInfo{}
	}
	if journalcmd.RawVolumeMutationCandidate(st.Run) {
		rep.add(suite.Path, st.Name, "unsupported_raw_volume_mutation", "raw FCSandbox Volume mutation is unsupported in E2E cases")
		return commandInfo{}
	}
	volumeAction, volumeErr := journalcmd.VolumeCommandAction(st.Run)
	if volumeErr != nil {
		rep.add(suite.Path, st.Name, "invalid_command_shape", volumeErr.Error())
		return commandInfo{}
	}
	if volumeAction != "" {
		if volumeAction == "delete" || volumeAction == "rm" || volumeAction == "remove" {
			if request, err := journalfile.ParseVolumeDeleteRequest(st.Run); err == nil && request.NoWait {
				rep.add(suite.Path, st.Name, "unsupported_volume_no_wait_delete", "owned Volume delete must wait for scoped absence")
			}
		}
		info := commandInfo{Positionals: []string{"sandbox", "volume", volumeAction}, Valid: true}
		if len(resources) > 0 && !resources["sandbox/volume"] {
			rep.add(suite.Path, st.Name, "invalid_command_shape", "command resource sandbox/volume is not declared in coverage registry")
		}
		return info
	}
	info := parseCommand(st.Run)
	if !info.Valid {
		rep.add(suite.Path, st.Name, "invalid_command_shape", "run must be a parseable ecctl command")
		return info
	}
	if info.Call {
		return info
	}
	if len(info.Positionals) < 2 {
		rep.add(suite.Path, st.Name, "invalid_command_shape", "resource command requires product and action")
		return info
	}
	resource := commandResource(info.Positionals, resources)
	if resource == "" {
		rep.add(suite.Path, st.Name, "invalid_command_shape", "resource command requires product and resource")
		return info
	}
	if len(resources) > 0 {
		if _, ok := resources[resource]; !ok {
			rep.add(suite.Path, st.Name, "invalid_command_shape", fmt.Sprintf("command resource %s is not declared in coverage registry", resource))
		}
	}
	return info
}

// checkPollPolicy enforces the safety boundary of assertion-level polling:
// only read-only get/list/logs run commands without teardown may retry, so a
// failing assertion can never re-run a mutation or a runner-local action.
// An optional poll.tolerate narrows the retry boundary to a declared subset of
// checks; it must name real expect/assert checks, leave at least one structural
// check non-tolerated, and only applies to a successful (exit 0) read.
func checkPollPolicy(rep *Report, suite *scenario.Suite, st scenario.Step, info commandInfo, verb string) {
	if st.Local != nil || !info.Valid || info.Call {
		rep.add(suite.Path, st.Name, "invalid_poll", "poll requires a parseable resource get/list/logs run command")
		return
	}
	if verb != "get" && verb != "list" && verb != "logs" {
		rep.add(suite.Path, st.Name, "invalid_poll", fmt.Sprintf("poll is only allowed on read-only get/list/logs commands, got %q", verb))
		return
	}
	if strings.TrimSpace(st.Teardown) != "" || strings.TrimSpace(st.TeardownRegion) != "" {
		rep.add(suite.Path, st.Name, "invalid_poll", "poll steps must not declare teardown")
		return
	}
	if _, _, err := st.Poll.Durations(); err != nil {
		rep.add(suite.Path, st.Name, "invalid_poll", err.Error())
	}
	checkPollTolerate(rep, suite, st)
}

// checkPollTolerate validates the optional poll.tolerate retry boundary. Each
// entry must be a literal (no template) expect path or assert expression
// declared on the same step, tolerate only applies to a successful exit-0 read,
// and at least one declared check must stay non-tolerated so a structural
// anomaly or real error still fails instead of being retried into a success.
func checkPollTolerate(rep *Report, suite *scenario.Suite, st scenario.Step) {
	if st.Poll == nil || len(st.Poll.Tolerate) == 0 {
		return
	}
	if st.Exit != nil && *st.Exit != 0 {
		rep.add(suite.Path, st.Name, "invalid_poll", "poll.tolerate only applies to a successful exit 0 read")
		return
	}
	declared := map[string]bool{}
	for _, pm := range st.Expect {
		declared[pm.Path] = true
	}
	for _, expr := range st.Assert {
		declared[expr] = true
	}
	tolerated := map[string]bool{}
	for _, entry := range st.Poll.Tolerate {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			rep.add(suite.Path, st.Name, "invalid_poll", "poll.tolerate entries must be non-empty")
			return
		}
		if strings.Contains(entry, "{{") {
			rep.add(suite.Path, st.Name, "invalid_poll", fmt.Sprintf("poll.tolerate entry %q must be a literal check, not a template", entry))
			return
		}
		if !declared[entry] {
			rep.add(suite.Path, st.Name, "invalid_poll", fmt.Sprintf("poll.tolerate entry %q must match a declared expect path or assert", entry))
			return
		}
		tolerated[entry] = true
	}
	for check := range declared {
		if !tolerated[check] {
			return
		}
	}
	rep.add(suite.Path, st.Name, "invalid_poll", "poll.tolerate must leave at least one declared check non-tolerated")
}

func parseCommand(run string) commandInfo {
	toks, err := shlex.Split(run)
	if err != nil || len(toks) == 0 || toks[0] != "ecctl" {
		return commandInfo{}
	}
	info := commandInfo{Valid: true}
	for _, tok := range toks[1:] {
		if strings.HasPrefix(tok, "-") {
			break
		}
		info.Positionals = append(info.Positionals, tok)
	}
	if len(info.Positionals) > 0 && info.Positionals[0] == "call" {
		info.Call = true
	}
	return info
}

func loadCoverageResources(path string) (map[string]bool, error) {
	out := map[string]bool{}
	if path == "" {
		return out, nil
	}
	reg, err := coverage.LoadRegistryFile(path)
	if err != nil {
		return nil, err
	}
	if err := coverage.ValidateExclusionFields(reg); err != nil {
		return nil, err
	}
	for productName, product := range reg.Resources {
		for resourceName := range product {
			out[productName+"/"+resourceName] = true
		}
	}
	// Excluded resources remain legal command resources so sibling cases may
	// still reference them in cross-resource dependency steps.
	for resource := range coverage.ExcludedResources(reg) {
		out[resource] = true
	}
	return out, nil
}

func suiteResources(suites []*scenario.Suite) map[string]bool {
	out := map[string]bool{}
	for _, suite := range suites {
		if suite.Resource != "" {
			out[suite.Resource] = true
		}
		for _, resource := range suite.Covers {
			out[resource] = true
		}
		for _, st := range suite.Steps {
			info := parseCommand(st.Run)
			if !info.Valid || info.Call {
				continue
			}
			resource, _ := commandResourceVerb(info.Positionals, nil)
			if resource != "" {
				out[resource] = true
			}
		}
	}
	return out
}

func commandResource(pos []string, resources map[string]bool) string {
	resource, _ := commandResourceVerb(pos, resources)
	return resource
}

func commandResourceVerb(pos []string, resources map[string]bool) (resource, verb string) {
	if len(pos) < 2 {
		return "", ""
	}
	product := pos[0]
	if len(resources) > 0 {
		if len(pos) >= 4 {
			nested := product + "/" + pos[2]
			if resources[nested] {
				return nested, pos[3]
			}
		}
		if len(pos) >= 3 {
			subresource := product + "/" + pos[1]
			if resources[subresource] {
				return subresource, pos[2]
			}
		}
		defaultResource := product + "/" + product
		if resources[defaultResource] {
			return defaultResource, pos[1]
		}
		return "", ""
	}
	if len(pos) >= 3 {
		return product + "/" + pos[1], pos[2]
	}
	return product + "/" + product, pos[1]
}

func templateRefs(text string) ([]templateRef, error) {
	t, err := template.New("lint").Funcs(template.FuncMap{"argv": vars.ShellQuote}).Parse(text)
	if err != nil {
		return nil, err
	}
	var refs []templateRef
	walkTemplate(t.Tree.Root, &refs)
	return refs, nil
}

func walkTemplate(node parse.Node, refs *[]templateRef) {
	switch n := node.(type) {
	case *parse.ListNode:
		for _, child := range n.Nodes {
			walkTemplate(child, refs)
		}
	case *parse.ActionNode:
		walkTemplate(n.Pipe, refs)
	case *parse.PipeNode:
		for _, cmd := range n.Cmds {
			walkTemplate(cmd, refs)
		}
	case *parse.CommandNode:
		for _, arg := range n.Args {
			walkTemplate(arg, refs)
		}
	case *parse.FieldNode:
		if len(n.Ident) > 0 {
			*refs = append(*refs, templateRef{Root: n.Ident[0], Path: append([]string(nil), n.Ident...)})
		}
	case *parse.IfNode:
		walkTemplate(n.Pipe, refs)
		walkTemplate(n.List, refs)
		if n.ElseList != nil {
			walkTemplate(n.ElseList, refs)
		}
	case *parse.RangeNode:
		walkTemplate(n.Pipe, refs)
		walkTemplate(n.List, refs)
		if n.ElseList != nil {
			walkTemplate(n.ElseList, refs)
		}
	case *parse.WithNode:
		walkTemplate(n.Pipe, refs)
		walkTemplate(n.List, refs)
		if n.ElseList != nil {
			walkTemplate(n.ElseList, refs)
		}
	}
}

func matcherStrings(m scenario.Matcher) []string {
	var out []string
	addAnyString(&out, m.Eq)
	addAnyString(&out, m.Ne)
	if m.HasPrefix {
		out = append(out, m.Prefix)
	}
	if m.HasSuffix {
		out = append(out, m.Suffix)
	}
	if m.HasContains {
		out = append(out, m.Contains)
	}
	if m.Regex != "" {
		out = append(out, m.Regex)
	}
	for _, v := range m.OneOf {
		addAnyString(&out, v)
	}
	if m.Each != nil {
		out = append(out, matcherStrings(*m.Each)...)
	}
	return out
}

func addAnyString(out *[]string, v any) {
	switch x := v.(type) {
	case string:
		*out = append(*out, x)
	case []any:
		for _, item := range x {
			addAnyString(out, item)
		}
	case map[string]any:
		for _, item := range x {
			addAnyString(out, item)
		}
	}
}

func loadInputKeys(dir, resource string) (map[string]bool, error) {
	out := map[string]bool{}
	name := strings.ReplaceAll(resource, "/", "-")
	for _, ext := range []string{".yaml", ".yml"} {
		path := filepath.Join(dir, name+ext)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		var values map[string]any
		if err := yaml.Unmarshal(data, &values); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for k := range values {
			out[k] = true
		}
		return out, nil
	}
	return out, nil
}

func commandTags(run string) map[string]bool {
	toks, err := shlex.Split(run)
	if err != nil {
		return map[string]bool{}
	}
	tags := map[string]bool{}
	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		if tok == "--tag" && i+1 < len(toks) {
			tags[toks[i+1]] = true
			i++
			continue
		}
		if strings.HasPrefix(tok, "--tag=") {
			tags[strings.TrimPrefix(tok, "--tag=")] = true
		}
	}
	return tags
}

func normalizePath(path, base string) string {
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) && base != "" {
		path = filepath.Join(base, path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return filepath.Clean(abs)
}

func sortedCoverageProducts(reg *coverage.Registry) []string {
	out := make([]string, 0, len(reg.Resources))
	for product := range reg.Resources {
		out = append(out, product)
	}
	sort.Strings(out)
	return out
}

func sortedCoverageResources(product coverage.RegistryProduct) []string {
	out := make([]string, 0, len(product))
	for resource := range product {
		out = append(out, resource)
	}
	sort.Strings(out)
	return out
}

func sortedCoverageOps(rr coverage.RegistryResource) []string {
	out := make([]string, 0, len(rr.Operations))
	for op := range rr.Operations {
		out = append(out, op)
	}
	sort.Strings(out)
	return out
}

func cloneSet(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (r *Report) add(path, step, code, msg string) {
	r.Errors = append(r.Errors, ValidationError{Path: path, Step: step, Code: code, Message: msg})
}
