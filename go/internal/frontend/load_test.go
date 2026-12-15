package frontend

import (
	"testing"
	"testing/fstest"

	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fileSystem(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, source := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(source)}
	}
	return fsys
}

func modulePaths(loaded LoadedProgram) []string {
	var paths []string
	for _, module := range loaded.Modules {
		paths = append(paths, module.Path)
	}
	return paths
}

func Test_Load(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		entry    string
		expected []string
	}{
		"no_imports": {
			files:    map[string]string{"main.tarn": "1"},
			entry:    "main.tarn",
			expected: nil,
		},
		"relative_to_file": {
			files: map[string]string{
				"app/main.tarn":     `g = use "./geometry.tarn"; 1`,
				"app/geometry.tarn": `x public = 1`,
			},
			entry:    "app/main.tarn",
			expected: []string{"app/geometry.tarn"},
		},
		"parent_folder": {
			files: map[string]string{
				"app/main.tarn":     `g = use "../lib/geometry.tarn"; 1`,
				"lib/geometry.tarn": `x public = 1`,
			},
			entry:    "app/main.tarn",
			expected: []string{"lib/geometry.tarn"},
		},
		"module_import_relative_to_module_file": {
			files: map[string]string{
				"main.tarn":  `a = use "./lib/a.tarn"; 1`,
				"lib/a.tarn": `b = use "../b.tarn"; x public = 1`,
				"b.tarn":     `y public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"b.tarn", "lib/a.tarn"},
		},
		"module_import_sibling_file": {
			files: map[string]string{
				"main.tarn":  `a = use "lib/a.tarn"; 1`,
				"lib/a.tarn": `b = use "./b.tarn"; x public = 1`,
				"lib/b.tarn": `y public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"lib/b.tarn", "lib/a.tarn"},
		},
		"dependencies_first": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; b = use "./b.tarn"; 1`,
				"a.tarn":    `b = use "./b.tarn"; x public = 1`,
				"b.tarn":    `y public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"b.tarn", "a.tarn"},
		},
		"sorted_by_path": {
			files: map[string]string{
				"main.tarn": `z = use "./z.tarn"; y = use "./y.tarn"; 1`,
				"z.tarn":    `x public = 1`,
				"y.tarn":    `x public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"y.tarn", "z.tarn"},
		},
		"loaded_once": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; b = use "./b.tarn"; c = use "./c.tarn"; 1`,
				"a.tarn":    `c = use "./c.tarn"; x public = 1`,
				"b.tarn":    `c = use "./c.tarn"; x public = 1`,
				"c.tarn":    `x public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"c.tarn", "a.tarn", "b.tarn"},
		},
		"same_file_two_labels": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; b = use "a.tarn"; 1`,
				"a.tarn":    `x public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"a.tarn"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			loaded, err := Load(fileSystem(tc.files), tc.entry)
			require.NoError(t, err)
			assert.Equal(t, tc.entry, loaded.Entry.Path)
			assert.Equal(t, tc.expected, modulePaths(loaded))
		})
	}
}

func Test_Load_Imports(t *testing.T) {
	fsys := fileSystem(map[string]string{
		"main.tarn": `geometry = use "./lib/geometry.tarn"; 1`,
		"lib/geometry.tarn": `
			util = use "./util.tarn"
			x public = 1
			`,
		"lib/util.tarn": `y public = 1`,
	})

	loaded, err := Load(fsys, "main.tarn")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"geometry": "lib/geometry.tarn"}, loaded.Entry.Imports)
	require.Len(t, loaded.Modules, 2)
	assert.Equal(t, map[string]string{"util": "lib/util.tarn"}, loaded.Modules[1].Imports)
}

func Test_Load_Error(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		expected error
		contains string
	}{
		"cycle": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; 1`,
				"a.tarn":    `b = use "./b.tarn"; x public = 1`,
				"b.tarn":    `a = use "./a.tarn"; y public = 1`,
			},
			expected: shared.ErrImportCycle,
			contains: "main.tarn → a.tarn → b.tarn → a.tarn",
		},
		"self_import": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; 1`,
				"a.tarn":    `a = use "./a.tarn"; x public = 1`,
			},
			expected: shared.ErrImportCycle,
			contains: "main.tarn → a.tarn → a.tarn",
		},
		"entry_import": {
			files: map[string]string{
				"main.tarn": `m = use "./main.tarn"; 1`,
			},
			expected: shared.ErrImportCycle,
			contains: "main.tarn → main.tarn",
		},
		"entry_import_from_module": {
			files: map[string]string{
				"app/main.tarn":  `a = use "./lib/a.tarn"; 1`,
				"app/lib/a.tarn": `app = use "../main.tarn"; x public = 1`,
			},
			expected: shared.ErrImportCycle,
			contains: "app/main.tarn → app/lib/a.tarn → app/main.tarn",
		},
		"not_found": {
			files: map[string]string{
				"main.tarn": `m = use "./missing.tarn"; 1`,
			},
			expected: shared.ErrModuleNotFound,
			contains: "missing.tarn",
		},
		"extension_omitted": {
			files: map[string]string{
				"main.tarn": `m = use "./m"; 1`,
				"m.tarn":    `x public = 1`,
			},
			expected: shared.ErrModuleNotFound,
			contains: "does not exist: m",
		},
		"folder": {
			files: map[string]string{
				"main.tarn": `m = use "./m.tarn"; 1`,
				"m/m.tarn":  `x public = 1`,
			},
			expected: shared.ErrModuleNotFound,
			contains: "m.tarn",
		},
		"outside_root": {
			files: map[string]string{
				"main.tarn": `m = use "../m.tarn"; 1`,
			},
			expected: shared.ErrModuleOutsideRoot,
		},
		"entry_parse_error": {
			files: map[string]string{
				"main.tarn": `x = )`,
			},
			expected: shared.ErrUnexpectedToken,
			contains: "main.tarn:1:5: ",
		},
		"module_parse_error": {
			files: map[string]string{
				"main.tarn": `m = use "./m.tarn"; 1`,
				"m.tarn":    `x public = )`,
			},
			expected: shared.ErrUnexpectedToken,
			contains: "m.tarn:1:12: ",
		},
		"nested_module_error": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; 1`,
				"a.tarn":    `b = use "./b.tarn"; x public = 1`,
			},
			expected: shared.ErrModuleNotFound,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			entry := "main.tarn"
			if _, ok := tc.files["app/main.tarn"]; ok {
				entry = "app/main.tarn"
			}

			_, err := Load(fileSystem(tc.files), entry)
			require.ErrorIs(t, err, tc.expected)
			assert.ErrorContains(t, err, tc.contains)
		})
	}
}

func Test_Load_EntryMissing(t *testing.T) {
	_, err := Load(fileSystem(map[string]string{}), "main.tarn")
	assert.ErrorContains(t, err, "main.tarn: ")
}
