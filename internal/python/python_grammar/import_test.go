package python_grammar

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImport(t *testing.T) {
	tests := []struct {
		Name                string
		ExpectedImports     []Import
		ExpectedFromImports []FromImport
	}{
		{
			Name:            "import foo",
			ExpectedImports: []Import{{Path: []string{"foo"}}},
		},
		{
			Name:            "import foo as alias",
			ExpectedImports: []Import{{Path: []string{"foo"}, Alias: "alias"}},
		},
		{
			Name:            "import foo.bar",
			ExpectedImports: []Import{{Path: []string{"foo", "bar"}}},
		},
		{
			Name:            "import foo.bar as alias",
			ExpectedImports: []Import{{Path: []string{"foo", "bar"}, Alias: "alias"}},
		},
		{
			Name:            "import foo   . bar",
			ExpectedImports: []Import{{Path: []string{"foo", "bar"}}},
		},
		{
			Name:            "  import foo",
			ExpectedImports: []Import{{Path: []string{"foo"}, Indented: true}},
		},
		{
			Name:            "   import foo.bar",
			ExpectedImports: []Import{{Path: []string{"foo", "bar"}, Indented: true}},
		},
		{
			Name:            "    import foo   . bar",
			ExpectedImports: []Import{{Path: []string{"foo", "bar"}, Indented: true}},
		},
		{
			Name:                "from foo import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo"}}},
		},
		{
			Name:                " from foo import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo"}, Indented: true}},
		},
		{
			Name:                "from foo import a, b",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (a)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (a, b)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (a,\n  b)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (\n    a,\n    b\n)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (\n    a,\n    b,\n)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo.bar import (a)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo", "bar"}}},
		},
		{
			Name:                "from foo.bar import (a, b)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo", "bar"}}},
		},
		{
			Name:                "from foo.bar import (a,\n  b)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo", "bar"}}},
		},
		{
			Name:                "from foo.bar import (\n    a,\n    b\n)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b"}}, Path: []string{"foo", "bar"}}},
		},
		{
			Name:                "from foo import *",
			ExpectedFromImports: []FromImport{{All: true, Path: []string{"foo"}}},
		},
		{
			Name:                "from .foo import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo"}, Relative: []bool{true}}},
		},
		{
			Name:                "from.foo import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo"}, Relative: []bool{true}}},
		},
		{
			Name:                "from .foo.bar import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Path: []string{"foo", "bar"}, Relative: []bool{true}}},
		},
		{
			Name:                "from . import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Relative: []bool{true}}},
		},
		{
			Name:                "from ... import a",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}}, Relative: []bool{true, true, true}}},
		},
		{
			Name:                "from foo import a as a_2, b as b_2",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a", Alias: "a_2"}, {Name: "b", Alias: "b_2"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (a as a_2)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a", Alias: "a_2"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (a, b as b_2)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a"}, {Name: "b", Alias: "b_2"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "from foo import (a as a_2,\n  b)",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "a", Alias: "a_2"}, {Name: "b"}}, Path: []string{"foo"}}},
		},
		{
			Name:                "        from foo.bar import Foo",
			ExpectedFromImports: []FromImport{{Names: []ImportedName{{Name: "Foo"}}, Indented: true, Path: []string{"foo", "bar"}}},
		},
		{
			Name: "''' import foo '''",
		},
		{
			Name:            "import foo\n''' import foo '''",
			ExpectedImports: []Import{{Path: []string{"foo"}}},
		},
		{
			Name:            "import foo\n''' import foo '''\nimport foo",
			ExpectedImports: []Import{{Path: []string{"foo"}}, {Path: []string{"foo"}}},
		},
		{
			Name:            "import foo\n''' import foo '''\nimport foo\n''' import foo '''\nimport foo",
			ExpectedImports: []Import{{Path: []string{"foo"}}, {Path: []string{"foo"}}, {Path: []string{"foo"}}},
		},
		{
			Name: "''' import foo '''",
		},
		{
			Name: "''' \nimport foo\n'''",
		},
		{
			Name: "import foo, bar.baz as b",
			ExpectedImports: []Import{{
				Path:  []string{"foo"},
				Extra: []ImportTarget{{Path: []string{"bar", "baz"}, Alias: "b"}},
			}},
		},
		{
			Name: "lazy import foo.bar as fb",
			ExpectedImports: []Import{{
				Lazy:  true,
				Path:  []string{"foo", "bar"},
				Alias: "fb",
			}},
		},
		{
			Name: "lazy from foo.bar import a, b as c",
			ExpectedFromImports: []FromImport{{
				Lazy:  true,
				Path:  []string{"foo", "bar"},
				Names: []ImportedName{{Name: "a"}, {Name: "b", Alias: "c"}},
			}},
		},
		{
			Name: "from foo import a, \\\n    b",
			ExpectedFromImports: []FromImport{{
				Path:  []string{"foo"},
				Names: []ImportedName{{Name: "a"}, {Name: "b"}},
			}},
		},
		{
			Name: "from foo import(a, b)",
			ExpectedFromImports: []FromImport{{
				Path:  []string{"foo"},
				Names: []ImportedName{{Name: "a"}, {Name: "b"}},
			}},
		},
		{
			Name:            `"""escaped \"\"\" import fake"""` + "\nimport real",
			ExpectedImports: []Import{{Path: []string{"real"}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)

			var content []byte
			if strings.HasSuffix(tt.Name, ".py") {
				var err error
				content, err = os.ReadFile(filepath.Join(".import_test", tt.Name))
				a.NoError(err)
			} else {
				content = []byte(tt.Name)
			}
			parsed, err := parser.ParseBytes("", content)
			a.NoError(err)

			var imports []Import
			var fromImports []FromImport

			for _, stmt := range parsed.Statements {
				switch {
				case stmt.Import != nil:
					imports = append(imports, *stmt.Import)
				case stmt.FromImport != nil:
					fromImports = append(fromImports, *stmt.FromImport)
				}
			}

			a.Equal(tt.ExpectedImports, imports)
			a.Equal(tt.ExpectedFromImports, fromImports)
		})
	}
}
