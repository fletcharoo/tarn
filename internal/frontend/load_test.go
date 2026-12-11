package frontend

import (
	"testing"
	"testing/fstest"

	"github.com/fletcharoo/tarn/internal/shared"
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

func filePaths(module Module) []string {
	var paths []string
	for _, file := range module.Files {
		paths = append(paths, file.Path)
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
				"app/main.tarn":       `g = use "./geometry"; 1`,
				"app/geometry/g.tarn": `x public = 1`,
			},
			entry:    "app/main.tarn",
			expected: []string{"app/geometry"},
		},
		"parent_folder": {
			files: map[string]string{
				"app/main.tarn":       `g = use "../lib/geometry"; 1`,
				"lib/geometry/g.tarn": `x public = 1`,
			},
			entry:    "app/main.tarn",
			expected: []string{"lib/geometry"},
		},
		"module_import_relative_to_module_file": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; 1`,
				"a/a.tarn":  `b = use "../b"; x public = 1`,
				"b/b.tarn":  `y public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"b", "a"},
		},
		"dependencies_first": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; b = use "./b"; 1`,
				"a/a.tarn":  `b = use "../b"; x public = 1`,
				"b/b.tarn":  `y public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"b", "a"},
		},
		"sorted_by_path": {
			files: map[string]string{
				"main.tarn": `z = use "./z"; y = use "./y"; 1`,
				"z/z.tarn":  `x public = 1`,
				"y/y.tarn":  `x public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"y", "z"},
		},
		"loaded_once": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; b = use "./b"; c = use "./c"; 1`,
				"a/a.tarn":  `c = use "../c"; x public = 1`,
				"b/b.tarn":  `c = use "../c"; x public = 1`,
				"c/c.tarn":  `x public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"c", "a", "b"},
		},
		"same_folder_two_labels": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; b = use "./a/"; 1`,
				"a/a.tarn":  `x public = 1`,
			},
			entry:    "main.tarn",
			expected: []string{"a"},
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

func Test_Load_ModuleFiles(t *testing.T) {
	fsys := fileSystem(map[string]string{
		"main.tarn":         `m = use "./m"; 1`,
		"m/b.tarn":          `y public = 1`,
		"m/a.tarn":          `x public = 1`,
		"m/notes.txt":       `not tarn`,
		"m/sub/c.tarn":      `z public = 1`,
		"m/sub.tarn/d.tarn": `w public = 1`,
	})

	loaded, err := Load(fsys, "main.tarn")
	require.NoError(t, err)
	require.Len(t, loaded.Modules, 1)
	assert.Equal(t, []string{"m/a.tarn", "m/b.tarn"}, filePaths(loaded.Modules[0]))
}

func Test_Load_Imports(t *testing.T) {
	fsys := fileSystem(map[string]string{
		"main.tarn": `geometry = use "./lib/geometry"; 1`,
		"lib/geometry/g.tarn": `
			util = use "../util"
			x public = 1
			`,
		"lib/util/u.tarn": `y public = 1`,
	})

	loaded, err := Load(fsys, "main.tarn")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"geometry": "lib/geometry"}, loaded.Entry.Imports)
	require.Len(t, loaded.Modules, 2)
	assert.Equal(t, map[string]string{"util": "lib/util"}, loaded.Modules[1].Files[0].Imports)
}

func Test_Load_Error(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		expected error
		contains string
	}{
		"cycle": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; 1`,
				"a/a.tarn":  `b = use "../b"; x public = 1`,
				"b/b.tarn":  `a = use "../a"; y public = 1`,
			},
			expected: shared.ErrImportCycle,
			contains: "main.tarn → a → b → a",
		},
		"self_import": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; 1`,
				"a/a.tarn":  `a = use "."; x public = 1`,
			},
			expected: shared.ErrImportCycle,
			contains: "main.tarn → a → a",
		},
		"entry_folder": {
			files: map[string]string{
				"main.tarn":  `m = use "."; 1`,
				"other.tarn": `x public = 1`,
			},
			expected: shared.ErrModuleIsEntryFolder,
		},
		"entry_folder_from_module": {
			files: map[string]string{
				"app/main.tarn": `a = use "./a"; 1`,
				"app/a/a.tarn":  `app = use ".."; x public = 1`,
			},
			expected: shared.ErrModuleIsEntryFolder,
		},
		"not_found": {
			files: map[string]string{
				"main.tarn": `m = use "./missing"; 1`,
			},
			expected: shared.ErrModuleNotFound,
			contains: "missing",
		},
		"not_folder": {
			files: map[string]string{
				"main.tarn": `m = use "./m.tarn"; 1`,
				"m.tarn":    `x public = 1`,
			},
			expected: shared.ErrModuleNotFolder,
		},
		"empty": {
			files: map[string]string{
				"main.tarn":    `m = use "./m"; 1`,
				"m/readme.txt": `nothing`,
				"m/sub/s.tarn": `x public = 1`,
			},
			expected: shared.ErrModuleEmpty,
		},
		"outside_root": {
			files: map[string]string{
				"main.tarn": `m = use "../m"; 1`,
			},
			expected: shared.ErrModuleOutsideRoot,
		},
		"entry_parse_error": {
			files: map[string]string{
				"main.tarn": `x = )`,
			},
			expected: shared.ErrUnexpectedToken,
			contains: "main.tarn: ",
		},
		"module_parse_error": {
			files: map[string]string{
				"main.tarn":  `m = use "./m"; 1`,
				"m/bad.tarn": `x public = )`,
			},
			expected: shared.ErrUnexpectedToken,
			contains: "m/bad.tarn: ",
		},
		"nested_module_error": {
			files: map[string]string{
				"main.tarn": `a = use "./a"; 1`,
				"a/a.tarn":  `b = use "../b"; x public = 1`,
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
