package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVisitor(t *testing.T) {
	const source = `package example

var version = 1

func (c Counter) Value() int {
	return c.value
}

type Counter struct {
	name string
	value int
}

func (c *Counter) Reset() { c.value = 0 }

func New() Counter { return Counter{} }
`
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "counter.go", source, 0)
	require.NoError(t, err)

	visitor := &Visitor{
		FileSet:     files,
		StructInfo:  make(map[string]*NodeInfo),
		PackageName: "example",
		Path:        "tmp/example/counter.go",
		TmpFolder:   "tmp",
	}
	ast.Walk(visitor, file)

	// Both receivers contribute to the same struct, even when a method
	// appears before the type declaration.
	assert.Equal(t, map[string]*NodeInfo{
		"/counter.go.(Counter)": {
			ObjectName:       "Counter",
			NumberAttributes: 2,
			NumberMethods:    2,
			NumberLines:      8,
			Line:             9,
		},
		"/counter.go": {
			NumberAttributes: 1,
			NumberMethods:    1,
			NumberLines:      1,
			Line:             3,
		},
	}, visitor.StructInfo)
}
