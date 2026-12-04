package archtest_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// The generator list of Мегамаркет's Report file (Plan 16, section D): the three methods of the advertising report.
var megamarketReport = generator{config: "megamarket-report", client: "megamarket/mmapi/report/report", goName: capitalFirst}

// megamarketReportMethod is one method of the Report file the wyo server calls: its address, and why it is allowed.
type megamarketReportMethod struct {
	path   string
	reason string
}

// megamarketReportMethods are the methods of the Report file that may be generated, each by its operation id. createReportRequest is
// the one method of Мегамаркет's four files that asks Мегамаркет to make something: a report file of the seller's own advertising
// data (MMC I of .agents/research/megamarket-official-documents-check-2026-12-04.md). It changes nothing of the seller's: no campaign,
// no price, no stock, no order. It is the only way to the report, so it is listed here by name, with its reason.
var megamarketReportMethods = map[string]megamarketReportMethod{
	"createReportRequest": {
		path:   "/api/merchantIntegration/report/v1/ads/create",
		reason: "asks Мегамаркет to make a report file of the seller's own advertising data and changes nothing of the seller's (MMC I)",
	},
	"getReportStatus": {path: "/api/merchantIntegration/report/v1/status/get", reason: "reads how far a report is"},
	"getReportFile":   {path: "/api/merchantIntegration/report/v1/file/get", reason: "reads a finished report's file"},
}

// reportFileProblems reads Мегамаркет's Report file and the generator's list written as text, and names every problem: a method of
// the file that is not one of the allowed three but is listed by the generator, an allowed method whose address is not the one
// allowed, and an allowed method the file lacks.
func reportFileProblems(file []byte, config string) []string {
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}

	if err := yaml.Unmarshal(file, &doc); err != nil {
		return []string{"the Report file is not YAML: " + err.Error()}
	}

	var problems []string

	found := map[string]bool{}

	for path, item := range doc.Paths {
		for _, node := range item {
			var op struct {
				ID string `yaml:"operationId"`
			}

			if node.Kind != yaml.MappingNode || node.Decode(&op) != nil || op.ID == "" {
				continue
			}

			allowed, ok := megamarketReportMethods[op.ID]
			found[op.ID] = ok

			switch {
			case !ok && strings.Contains(config, op.ID):
				problems = append(problems, op.ID+" at "+path+" is listed by the generator and is not one of the three allowed by name")
			case ok && allowed.path != path:
				problems = append(problems, op.ID+" is at "+path+", not at "+allowed.path+": "+allowed.reason)
			}
		}
	}

	for id := range megamarketReportMethods {
		if !found[id] {
			problems = append(problems, id+" is allowed and is no method of the Report file")
		}
	}

	slices.Sort(problems)

	return problems
}

func TestTheGeneratorsListOfMegamarketsReportFileNamesExactlyTheThreeMethodsOfTheAdvertisingReport(t *testing.T) {
	t.Parallel()

	megamarketReport.listsExactly(t, []string{"createReportRequest", "getReportStatus", "getReportFile"})
}

// TestNoMethodOfMegamarketsReportFileThatChangesTheSellersDataIsGenerated: the Report file holds three methods and all three are
// allowed by name, each with its reason; createReportRequest asks for a report file to be made and is the only one that asks for
// anything. A method of the file that is not allowed is never listed.
func TestNoMethodOfMegamarketsReportFileThatChangesTheSellersDataIsGenerated(t *testing.T) {
	t.Parallel()

	megamarketReportFileChangesNothing(t)
}

// megamarketReportFileChangesNothing checks the committed Report file against the generator's committed list.
func megamarketReportFileChangesNothing(t *testing.T) {
	t.Helper()

	file, err := os.ReadFile(moduleRoot + "/api/megamarket/docs_report_openapi.yaml")
	if err != nil {
		t.Fatalf("read Мегамаркет's Report file: %v", err)
	}

	config, _ := megamarketReport.read(t)

	for _, problem := range reportFileProblems(file, config) {
		t.Error(problem)
	}
}

func TestAMethodOfTheReportFileThatIsNotAllowedByNameIsCaught(t *testing.T) {
	t.Parallel()

	const report = `
paths:
  /api/merchantIntegration/report/v1/ads/create:
    post: {operationId: createReportRequest}
  /api/merchantIntegration/report/v1/status/get:
    post: {operationId: getReportStatus}
  /api/merchantIntegration/report/v1/file/get:
    post: {operationId: getReportFile}
`

	cases := []struct {
		name   string
		file   string
		config string
		want   []string
	}{
		{name: "the three allowed, nothing else", file: report, config: "createReportRequest\ngetReportStatus\ngetReportFile\n"},
		{
			name: "a method that stops a campaign and is listed",
			file: report + `
  /api/merchantIntegration/report/v1/ads/stop:
    post: {operationId: stopCampaign}
`,
			config: "createReportRequest\ngetReportStatus\ngetReportFile\nstopCampaign\n",
			want:   []string{"stopCampaign at /api/merchantIntegration/report/v1/ads/stop is listed by the generator and is not one of the three allowed by name"},
		},
		{
			name: "a method that is in the file and not listed is not generated",
			file: report + `
  /api/merchantIntegration/report/v1/ads/stop:
    post: {operationId: stopCampaign}
`,
			config: "createReportRequest\ngetReportStatus\ngetReportFile\n",
		},
		{
			name:   "the creating method moved to another address",
			file:   strings.Replace(report, "/ads/create", "/ads/start", 1),
			config: "createReportRequest\ngetReportStatus\ngetReportFile\n",
			want: []string{"createReportRequest is at /api/merchantIntegration/report/v1/ads/start, not at " +
				"/api/merchantIntegration/report/v1/ads/create: asks Мегамаркет to make a report file of the seller's own advertising data " +
				"and changes nothing of the seller's (MMC I)"},
		},
		{
			name:   "an allowed method the file lacks",
			file:   strings.Replace(report, "getReportFile", "getSomethingElse", 1),
			config: "createReportRequest\ngetReportStatus\ngetReportFile\n",
			want:   []string{"getReportFile is allowed and is no method of the Report file"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := reportFileProblems([]byte(tc.file), tc.config)
			if !slices.Equal(got, tc.want) {
				t.Errorf("problems\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}
