package memadapter

import (
	stdsync "sync"

	"github.com/prankyman/wyo/internal/marketplace"
)

// Filing is a selling marketplace in memory whose money comes only in a file the owner loads (money.file, Plan 16): the files
// it knows by their bytes, each with the document it reads from them; any other file is refused, as a file that is not the
// marketplace's report.
type Filing struct {
	*Selling

	mu    stdsync.Mutex
	files map[string]marketplace.MoneyDocument
	reads int
}

// CodeNotAReport is the refusal of a file the filing marketplace does not know.
const CodeNotAReport = "not_a_report"

// NewFiling returns the filing marketplace in memory.
func NewFiling() *Filing {
	return &Filing{Selling: NewSelling(10), files: map[string]marketplace.MoneyDocument{}}
}

// Describe implements marketplace.Adapter.
func (f *Filing) Describe() marketplace.Description {
	d := f.Selling.Describe()
	d.Capabilities = append(d.Capabilities, marketplace.MoneyFile)

	return d
}

// Capable implements marketplace.Adapter.
func (f *Filing) Capable(c marketplace.Capability, test bool) bool {
	return f.Describe().Supports(c) && (c != marketplace.SalesRead || !test)
}

// PutFile makes the bytes of file read as the document.
func (f *Filing) PutFile(file string, doc marketplace.MoneyDocument) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.files[file] = doc
}

// ReadMoneyFile implements marketplace.MoneyFileReader: it reads only the bytes it is given.
func (f *Filing) ReadMoneyFile(file []byte) (marketplace.MoneyDocument, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.reads++

	doc, ok := f.files[string(file)]
	if !ok {
		return marketplace.MoneyDocument{}, &marketplace.Refusal{Code: CodeNotAReport}
	}

	return doc, nil
}

// FileReads says how many files were read.
func (f *Filing) FileReads() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.reads
}
