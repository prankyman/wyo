package archtest_test

import (
	"os"
	"testing"

	"go.yaml.in/yaml/v4"
)

// The generator list of Wildberries' finance file: the weekly realization report (Plan 11), its list and its rows.
var wildberriesFinances = generator{config: "wildberries-finances", client: "wildberries/wbapi/finances/finances", goName: capitalFirst}

// wildberriesFinanceMethods are the two methods of the money documents of Wildberries (Plan 11, section B).
var wildberriesFinanceMethods = []string{"postV1SalesReportsList", "postV1SalesReportsDetailedReportId"}

func TestTheGeneratorsListOfWildberriesFinancesNamesExactlyTheMethodsThePlansNeed(t *testing.T) {
	t.Parallel()

	wildberriesFinances.listsExactly(t, wildberriesFinanceMethods)
}

// operation is what the test reads of one method of a Wildberries file: its name and the file's mark of a method that only
// reads.
type operation struct {
	ID       string `yaml:"operationId"`
	ReadOnly bool   `yaml:"x-readonly-method"`
}

// TestNoWritingMethodOfMoneyIsGeneratedInThisRepository: the money documents are only read (Plan 11, rule 7: «Nothing is
// written to a marketplace, ever»). Every method of Wildberries' finance file that is generated carries the file's own mark of
// a method that only reads (x-readonly-method: true); Ozon's and Яндекс Маркет's money methods are listed by name in their
// lists, and none of them writes.
func TestNoWritingMethodOfMoneyIsGeneratedInThisRepository(t *testing.T) {
	t.Parallel()

	onlyRead(t, "13-finances.yaml", wildberriesFinanceMethods)

	// Мегамаркет's API has no money method (MMC G1): its Report file holds the three methods of the advertising report and no other.
	megamarketReportFileChangesNothing(t)
}

// onlyRead fails for each method of a Wildberries description file that lacks the file's own mark of a method that only reads
// (x-readonly-method: true).
func onlyRead(t *testing.T, file string, methods []string) {
	t.Helper()

	raw, err := os.ReadFile(moduleRoot + "/api/wildberries/" + file) //nolint:gosec // the file names are the test's own constants
	if err != nil {
		t.Fatalf("read Wildberries' file %s: %v", file, err)
	}

	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}

	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("read Wildberries' file %s as YAML: %v", file, err)
	}

	reading := map[string]bool{}

	for _, item := range doc.Paths {
		for _, node := range item {
			var op operation
			if node.Kind == yaml.MappingNode && node.Decode(&op) == nil {
				reading[op.ID] = op.ReadOnly
			}
		}
	}

	for _, op := range methods {
		if !reading[op] {
			t.Errorf("%s is generated from Wildberries' file %s without the file's mark of a method that only reads", op, file)
		}
	}
}
