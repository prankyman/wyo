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

	raw, err := os.ReadFile(moduleRoot + "/api/wildberries/13-finances.yaml")
	if err != nil {
		t.Fatalf("read Wildberries' finance file: %v", err)
	}

	var file struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}

	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatalf("read Wildberries' finance file as YAML: %v", err)
	}

	reading := map[string]bool{}

	for _, item := range file.Paths {
		for _, node := range item {
			var op operation
			if node.Kind == yaml.MappingNode && node.Decode(&op) == nil {
				reading[op.ID] = op.ReadOnly
			}
		}
	}

	for _, op := range wildberriesFinanceMethods {
		if !reading[op] {
			t.Errorf("%s is generated from Wildberries' finance file without the file's mark of a method that only reads", op)
		}
	}
}
