package frontend

import (
	"strings"
	"testing"

	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func compileFiles(files map[string]string) error {
	loaded, err := Load(fileSystem(files), "main.tarn")
	if err != nil {
		return err
	}

	_, err = CompileProgram(loaded, nil)
	return err
}

func Test_ErrorPosition(t *testing.T) {
	testCases := map[string]struct {
		source   string
		position string
		expected error
	}{
		"function_result": {
			source:   "greet function<name string -> string> = [\n\tlength(name)\n]\n0",
			position: "2:2",
			expected: shared.ErrTypeMismatch,
		},
		"function_result_assignment": {
			source:   "f function<n number -> string> = [\n\tx = n\n]\n0",
			position: "2:2",
			expected: shared.ErrTypeMismatch,
		},
		"binary_operator": {
			source:   `"a" < "b"`,
			position: "1:5",
			expected: shared.ErrOperatorKindMismatch,
		},
		"negative_number_operator": {
			source:   "x = \"a\"\nx -1",
			position: "2:3",
			expected: shared.ErrOperatorKindMismatch,
		},
		"call_argument": {
			source:   "add function<a number, b number -> number> = [a + b]\nadd(1, \"two\")",
			position: "2:8",
			expected: shared.ErrTypeMismatch,
		},
		"call_argument_count": {
			source:   "add function<a number, b number -> number> = [a + b]\nx = add(1, 2, 3)\nx",
			position: "2:5",
			expected: shared.ErrCallArgCount,
		},
		"pipe_on_next_line": {
			source:   "x = 1\nx\n:missing()",
			position: "3:2",
			expected: shared.ErrVariableNotDefined,
		},
		"index": {
			source:   "x = 1\nx.(0)",
			position: "2:2",
			expected: shared.ErrNotIndexable,
		},
		"field_access": {
			source:   "point record = [x number]\np point = {x = 1}\np.y",
			position: "3:2",
			expected: shared.ErrRecordNoField,
		},
		"record_with": {
			source:   "x = 1\nx with {a = 1}",
			position: "2:3",
			expected: shared.ErrNotRecord,
		},
		"undefined_variable": {
			source:   "x = 1\n  y",
			position: "2:3",
			expected: shared.ErrVariableNotDefined,
		},
		"interpolation": {
			source:   `"a%(missing)b"`,
			position: "1:5",
			expected: shared.ErrVariableNotDefined,
		},
		"immutable_assignment": {
			source:   "x = 1\nx = 2",
			position: "2:1",
			expected: shared.ErrVariableNotMutable,
		},
		"destructure": {
			source:   "x = 1\na, b = x\n0",
			position: "2:1",
			expected: shared.ErrDestructureNotTuple,
		},
		"match_not_exhaustive": {
			source:   "x = true\ny = match x [\n\ttrue 1\n]\ny",
			position: "2:5",
			expected: shared.ErrMatchNotExhaustive,
		},
		"match_redundant_arm": {
			source:   "color enum = [ red green ]\nc = color.red\nmatch c [\n\tcolor.red 1\n\tcolor.red 2\n\t_ 3\n]",
			position: "5:2",
			expected: shared.ErrMatchRedundantArm,
		},
		"record_field_type": {
			source:   "point record = [\n\tx nope\n]\n0",
			position: "2:2",
			expected: shared.ErrUnknownType,
		},
		"duplicate_type": {
			source:   "a enum = [ x ]\na enum = [ y ]\n0",
			position: "2:1",
			expected: shared.ErrTypeAlreadyDefined,
		},
		"duplicate_map_key": {
			source:   "m = {1 = 2, 1 = 3}\n0",
			position: "1:5",
			expected: shared.ErrMapDuplicateKey,
		},
		"routine_not_waited": {
			source:   "f function<n number -> number> = [n]\nh = spawn f(1)\n0",
			position: "3:1",
			expected: shared.ErrRoutineNotWaited,
		},
		"unexpected_token": {
			source:   "x = 1\ny = )",
			position: "2:5",
			expected: shared.ErrUnexpectedToken,
		},
		"missing_close_token": {
			source:   "x = [\n\t1\n",
			position: "3:1",
			expected: shared.ErrMissingBlockCloseToken,
		},
		"invalid_rune": {
			source:   "x = 1\n  @",
			position: "2:3",
			expected: ErrInvalidRune,
		},
		"unterminated_string": {
			source:   `x = "abc`,
			position: "1:5",
			expected: shared.ErrUnexpectedEOF,
		},
		"when_condition_not_bool": {
			source:   "f function<-> number> = [\n\twhen 1 (2)\n\t3\n]\nf()",
			position: "2:2",
			expected: shared.ErrWhenConditionNotBool,
		},
		"when_result_kind": {
			source:   "f function<-> number> = [\n\twhen true (\"x\")\n\t3\n]\nf()",
			position: "2:2",
			expected: shared.ErrWhenResultKind,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			err := compileFiles(map[string]string{"main.tarn": tc.source})
			require.ErrorIs(t, err, tc.expected)
			assert.True(t, strings.HasPrefix(err.Error(), "main.tarn:"+tc.position+": "), err.Error())
		})
	}
}

func Test_ErrorPosition_Modules(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		prefix   string
		expected error
	}{
		"module_body": {
			files: map[string]string{
				"main.tarn": `m = use "./m.tarn"; 1`,
				"m.tarn":    "x public = 1\ny public string = x",
			},
			prefix:   "m.tarn:2:19: ",
			expected: shared.ErrTypeMismatch,
		},
		"generic_instantiated_by_importer": {
			files: map[string]string{
				"main.tarn": `m = use "./m.tarn"; m.count({1 = 2})`,
				"m.tarn":    "count public function<k *T -> number> = [\n\tc map<*T, number>\n\tlength(c)\n]",
			},
			prefix:   "m.tarn:2:2: ",
			expected: shared.ErrMapKeyKind,
		},
		"private_record_field": {
			files: map[string]string{
				"main.tarn": "m = use \"./m.tarn\"\np m.point\np.x",
				"m.tarn":    `point public record = [x number]`,
			},
			prefix:   "main.tarn:3:2: ",
			expected: shared.ErrRecordFieldNotPublic,
		},
		"public_field_in_block": {
			files: map[string]string{
				"main.tarn": `m = use "./m.tarn"; 1`,
				"m.tarn":    "x public number = (\n\tp record = [y public number]\n\t1\n)",
			},
			prefix:   "m.tarn:2:14: ",
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"module_not_found": {
			files: map[string]string{
				"main.tarn": "x = 1\nm = use \"./m.tarn\"",
			},
			prefix:   "main.tarn:2:1: ",
			expected: shared.ErrModuleNotFound,
		},
		"import_cycle": {
			files: map[string]string{
				"main.tarn": `a = use "./a.tarn"; 1`,
				"a.tarn":    `m = use "./main.tarn"; x public = 1`,
			},
			prefix:   "a.tarn:1:1: ",
			expected: shared.ErrImportCycle,
		},
		"outside_root": {
			files: map[string]string{
				"main.tarn": `m = use "../m.tarn"; 1`,
			},
			prefix:   "main.tarn:1:1: ",
			expected: shared.ErrModuleOutsideRoot,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			err := compileFiles(tc.files)
			require.ErrorIs(t, err, tc.expected)
			assert.True(t, strings.HasPrefix(err.Error(), tc.prefix), err.Error())
		})
	}
}
