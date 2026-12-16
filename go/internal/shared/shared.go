package shared

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

const (
	InvalidNumberErrorID      = math.MaxInt64
	InvalidNumberErrorMessage = "invalid number"
	FirstExternErrorID        = math.MaxInt64 - 1
	StrSetNotOneCodePoint     = "string index value must be exactly one code point"
	MapKeyNaN                 = "map key can't be nan"
	MapKeyNotFound            = "map key not found"
	SliceOutOfRange           = "slice bounds out of range"
)

var (
	ErrUnexpectedEOF          = errors.New("unexpected EOF")
	ErrUnexpectedToken        = errors.New("unexpected token")
	ErrFailPeekToken          = errors.New("failed to peek the next token")
	ErrMissingBlockCloseToken = errors.New("missing block close token")
	ErrFailParseNumber        = errors.New("failed to parse number")
	ErrFailConvertID          = errors.New("failed to convert block ID to int")
	ErrInvalidAssignment      = errors.New("can't assign to this expression")
	ErrExprNotSupported       = errors.New("expression type is not yet supported")
	ErrEmptyBlock             = errors.New("block is empty; block must have at least 1 instruction")
	ErrEmptyListLiteral       = errors.New("list literal is empty; lists must have at least 1 value")
	ErrListMixedKinds         = errors.New("list has multiple different kinds; every value in a list must be of the same kind")
	ErrVariableNotDefined     = errors.New("variable is not defined")
	ErrVariableNotMutable     = errors.New("attempting to assign an immutable variable")
	ErrNoBlocks               = errors.New("program has no blocks; program must have at least 1 block")
	ErrBlockHasResult         = errors.New("block already has a result instruction; blocks must have exactly 1 result instruction")
	ErrNoExit                 = errors.New("block must end with exit, tail_call, jmp, jif, unreachable, or panic")
	ErrExitKindNotResultKind  = errors.New("exit instruction kind does not match block result kind")
	ErrRegisterOutOfBounds    = errors.New("register number is out of bounds")
	ErrRegistersNotSameKind   = errors.New("two registers are not the same kind")
	ErrRegisterNotNumber      = errors.New("register is not of kind number")
	ErrRegisterNotString      = errors.New("register is not of kind string")
	ErrRegisterNotBool        = errors.New("register is not of kind bool")
	ErrRegisterNotList        = errors.New("register is not of kind list")
	ErrRegisterNotListKind    = errors.New("register is not the subKind of list")
	ErrListNoSubKind          = errors.New("declared list has no sub kind")
	ErrRegisterNotTuple       = errors.New("register is not of kind tuple")
	ErrRegisterNotTupleKind   = errors.New("register is not the subKind of tuple")
	ErrTupleNoSubKind         = errors.New("declared tuple has no sub kind")
	ErrEmptyTupleLiteral      = errors.New("tuple literal is empty; tuples must have at least 1 value")
	ErrTupleIndexNotLiteral   = errors.New("tuple index must be a whole number literal")
	ErrTupleIndexOutOfBounds  = errors.New("tuple index is out of bounds")
	ErrNotIndexable           = errors.New("expression is not indexable; only lists, tuples, strings, and maps can be indexed")
	ErrNotSliceable           = errors.New("expression is not sliceable; only lists and strings can be sliced")
	ErrSliceBoundNotNumber    = errors.New("slice bounds are not of kind number")
	ErrUnsupportedKind        = errors.New("unsupported kind")
	ErrInvalidRune            = errors.New("invalid rune")
	ErrNumberHasDecimal       = errors.New("number already has a decimal")
	ErrUnknownOpcode          = errors.New("unknown opcode")
	ErrUnknownType            = errors.New("unknown type")
	ErrInvalidTypeParams      = errors.New("invalid type parameters")
	ErrTypeMismatch           = errors.New("value does not match declared type")
	ErrBlockAlreadyExists     = errors.New("block already exists")
	ErrLineLabelNotDeclared   = errors.New("line label has not been declared")
	ErrMatchNoArms            = errors.New("match has no arms; match must have at least 1 arm")
	ErrMatchDefaultNotLast    = errors.New("match default arm is not last; \"_\" must be the last arm")
	ErrMatchInvalidPattern    = errors.New("invalid match pattern; expected a literal, \"_\", or a label and type")
	ErrMatchNotExhaustive     = errors.New("match is not exhaustive; match must have a \"_\" arm or cover every case")
	ErrMatchGuardNotBool      = errors.New("match guard is not of kind bool")
	ErrMatchPatternKind       = errors.New("match pattern is not the same kind as the match subject")
	ErrEachNotIterable        = errors.New("each subject is not of kind list, string, or map")
	ErrEachRangeNotNumber     = errors.New("each range bounds are not of kind number")
	ErrWhileConditionNotBool  = errors.New("while condition is not of kind bool")
	ErrUnionTooFewKinds       = errors.New("union has too few kinds; unions must have at least 2 kinds")
	ErrUnionDuplicateKind     = errors.New("union has duplicate kinds; every kind in a union must be unique")
	ErrRegisterNotUnion       = errors.New("register is not of kind union")
	ErrRegisterNotUnionMember = errors.New("register kind is not a member of the union")
	ErrUnionWrongMember       = errors.New("union does not currently hold this kind")
	ErrRecordNoFields         = errors.New("record has no fields; records must have at least 1 field")
	ErrRecordDuplicateField   = errors.New("record has duplicate fields; every field in a record must be unique")
	ErrRecordNoField          = errors.New("record does not have this field")
	ErrRecordUnknownReference = errors.New("record reference does not name an enclosing record")
	ErrRecordEmbedNotDefined  = errors.New("embedded record is defined later or is part of this record's cycle; only records defined above can be embedded")
	ErrRecordNoBaseCase       = errors.New("recursive record has no base case; every cycle must pass through a list, map, or union member that doesn't lead back")
	ErrRegisterNotRecord      = errors.New("register is not of kind record")
	ErrRecordFieldOutOfBounds = errors.New("record field index is out of bounds")
	ErrRegisterNotRecordKind  = errors.New("register is not the kind of the record field")
	ErrRecordMutable          = errors.New("record type can't be mutable; mutability is set when declaring a variable")
	ErrRecordFieldMutable     = errors.New("record field can't be mutable; mutability is set when declaring a variable")
	ErrTypeAlreadyDefined     = errors.New("type is already defined")
	ErrBlockEndsWithType      = errors.New("block ends with a type definition; blocks must end with an expression that has a value")
	ErrRecordLiteralNoType    = errors.New("record literal has no record type; it must be assigned to something declared as a record type")
	ErrNotRecord              = errors.New("expression is not a record; only records have fields")
	ErrParamNotFirst          = errors.New("param is not the first declaration; blocks can have at most 1 param and it must be declared first")
	ErrBlockHasParent         = errors.New("block already has a parent; blocks can have at most 1 parent")
	ErrBlockNotFound          = errors.New("block does not exist")
	ErrEntryBlockHasParam     = errors.New("entry block has a param; block 0 can't have a param")
	ErrEntryBlockHasParent    = errors.New("entry block has a parent; block 0 can't have a parent")
	ErrRegisterNotFunction    = errors.New("register is not of kind function")
	ErrFunctionKindMismatch   = errors.New("function kind does not match the block's param and result kinds")
	ErrBlockNotChild          = errors.New("block is not a child of the current block; func_new can only create functions from blocks whose parent is the current block")
	ErrCallArgMismatch        = errors.New("call arg does not match the function; pass an arg only to functions that have a param")
	ErrRegisterNotParamKind   = errors.New("register is not the param kind of the function")
	ErrRegisterNotResultKind  = errors.New("register is not the result kind of the function")
	ErrRegisterNotRoutine     = errors.New("register is not of kind routine")
	ErrRegisterNotWaitedKind  = errors.New("register is not the waited kind of the source register")
	ErrTailCallResultKind     = errors.New("tail_call function result kind does not match block result kind")
	ErrFunctionNotSet         = errors.New("function value is not set")
	ErrUnreachable            = errors.New("reached unreachable instruction")
	ErrOuterDepthInvalid      = errors.New("outer depth is invalid; depth must be at least 1")
	ErrBlockNoParent          = errors.New("block has no parent; outer depth is deeper than the block's parents")
	ErrFunctionNoOutput       = errors.New("function has no output; functions must have at least 1 output")
	ErrFunctionDuplicateParam = errors.New("function has duplicate params; every param in a function must be unique")
	ErrFunctionNoBody         = errors.New("function has no body; functions must be assigned a block when declared")
	ErrFunctionLiteralNoType  = errors.New("block has no function type; it must be assigned to something declared as a function type")
	ErrNotFunction            = errors.New("expression is not a function; only functions can be called")
	ErrCallArgCount           = errors.New("call has the wrong number of args for the function")
	ErrPipeTargetNotCall      = errors.New("pipe target is not a call, match, or each; a pipe must end in a call like value:f()")
	ErrDestructureNotTuple    = errors.New("destructured value is not of kind tuple; only tuples can be destructured")
	ErrDestructureCount       = errors.New("destructure has the wrong number of targets for the tuple")
	ErrDestructureDuplicate   = errors.New("destructure has duplicate labels; every label in a destructure must be unique")
	ErrConcatKindMismatch     = errors.New("concat operands are not the same kind; both must be strings or lists of the same kind")
	ErrLenUnsupportedKind     = errors.New("len source must be a string, list, tuple, record, error, or map")
	ErrBuiltinReserved        = errors.New("name is reserved for a builtin")
	ErrBuiltinNotValue        = errors.New("builtin function can only be called, not used as a value")
	ErrRegisterNotError       = errors.New("register is not of kind error")
	ErrErrorIDInvalid         = errors.New("error id is invalid; error ids must be at least 0")
	ErrErrorPartKind          = errors.New("err_concat right operand is not of kind error or string")
	ErrToNumberDestKind       = errors.New("to_num destination must be a union of exactly number and error")
	ErrToNumberNotString      = errors.New("tonumber arg must be a string")
	ErrErrorNoMessage         = errors.New("error declaration has no message; errors must be declared with a string literal like errFoo error = \"message\"")
	ErrBlockHasExtern         = errors.New("block already has an extern; blocks can have at most 1 extern")
	ErrEntryBlockExtern       = errors.New("entry block is an extern; block 0 can't be an extern")
	ErrExternHasBody          = errors.New("extern block has a body; extern blocks can only have a result, a param, and an extern")
	ErrExternHasParent        = errors.New("extern block has a parent; extern blocks can't have a parent")
	ErrExternNameInvalid      = errors.New("extern name is invalid; extern names must be non-empty and only contain letters, digits, \"_\", and \".\"")
	ErrExternNotFound         = errors.New("extern function was not provided")
	ErrExternKindMismatch     = errors.New("extern function kind does not match the extern block's param and result kinds")
	ErrExternNotLinked        = errors.New("extern block was not linked; call Link before Run")

	ErrPropagateNotErrorUnion   = errors.New("? operand is not a union with error; ? only works on values like number or error")
	ErrPropagateResultKind      = errors.New("? is in a function whose result kind can't hold an error; the function must return error or a union with error")
	ErrBreakOutsideEach         = errors.New("break is outside an each or while; break can only exit an each or while body in the same function")
	ErrSpawnNotCall             = errors.New("spawn is not followed by a call; spawn only takes a function call like spawn f(x)")
	ErrRoutineResult            = errors.New("function output contains a routine; routines can't be returned from functions")
	ErrRoutineExtern            = errors.New("extern function kind contains a routine; externs can't take or return routines")
	ErrRoutineInRecord          = errors.New("record field contains a routine; routines can't be stored in records")
	ErrRoutineTypeVar           = errors.New("type var is bound to a kind containing a routine; routines can't be generic values")
	ErrRoutineCaptured          = errors.New("routine is used from inside another function; routines can't be captured by functions")
	ErrRoutineMoved             = errors.New("routine was already waited or moved; each routine can only be used once")
	ErrRoutineOverwritten       = errors.New("routine is overwritten before it was waited or moved")
	ErrRoutineNotWaited         = errors.New("routine is not waited before its scope ends; wait on it or move it")
	ErrRoutinePendingAtExit     = errors.New("function exits while a routine is not waited; wait on every routine before the function returns")
	ErrRoutineMaybeWaited       = errors.New("routine is waited or moved in only some branches; every branch must use the same routines")
	ErrRoutineMovedInLoop       = errors.New("routine from outside an each or while is waited or moved inside it; an each or while must leave outer routines as it found them")
	ErrRoutineOperation         = errors.New("operation is not allowed on a value containing a routine; only wait, length, and moving it are allowed")
	ErrWaitNoRoutine            = errors.New("wait arg contains no routine")
	ErrExternInvalidType        = errors.New("extern has an invalid type; it must be assigned to a label declared as a function type or error")
	ErrExternErrorNotFound      = errors.New("extern error was not provided")
	ErrExternErrorDuplicate     = errors.New("extern error name is used by two different errors")
	ErrPublicMutable            = errors.New("public can't be used with mutable; only immutable declarations can be public")
	ErrPublicNotModuleTopLevel  = errors.New("public is only allowed at the top level of a module file")
	ErrUseNotTopOfFile          = errors.New("use is only allowed at the top level of a file, before every other statement")
	ErrUseEmbedded              = errors.New("use isn't supported in embedded tarn; embedded programs have no modules")
	ErrModuleNotFound           = errors.New("module file does not exist")
	ErrModuleOutsideRoot        = errors.New("module path is outside the file system root")
	ErrImportCycle              = errors.New("import cycle; modules can't import each other in a loop")
	ErrModuleBodyNotDeclaration = errors.New("module statement is not a declaration; a module file's top level can only declare variables, functions, errors, externs, records, and uses")
	ErrModuleMemberNotFound     = errors.New("module has no member with this name")
	ErrModuleMemberNotPublic    = errors.New("module member is not public")
	ErrRecordFieldNotPublic     = errors.New("record field is not public")
	ErrRecordNoMethod           = errors.New("record does not have this method")
	ErrMethodNotPublic          = errors.New("method is not public")
	ErrMethodDuplicate          = errors.New("record already has this method")
	ErrMethodFieldConflict      = errors.New("record field already has this method's name")
	ErrMethodReceiverNotRecord  = errors.New("method receiver must be a record declared in the same scope")
	ErrMethodMutable            = errors.New("method can't be mutable")
	ErrGenericMethod            = errors.New("method receiver can't be generic")
	ErrModuleNotValue           = errors.New("module can only be used to reach its public members, not as a value")
	ErrLabelAlreadyDeclared     = errors.New("label is already declared")
	ErrEntryResultNotNumber     = errors.New("entry file result is not a number; the result is the exit code")
	ErrInvalidExitCode          = errors.New("exit code must be a whole number from 0 to 255")
	ErrRegisterNotMap           = errors.New("register is not of kind map")
	ErrRegisterNotMapKeyKind    = errors.New("register is not the key kind of map")
	ErrRegisterNotMapValueKind  = errors.New("register is not the value kind of map")
	ErrMapKeyKind               = errors.New("map key type can't contain functions, errors, or maps")
	ErrMapMixedKinds            = errors.New("map has multiple different key or value kinds; every key and every value in a map must be of the same kind")
	ErrMapDuplicateKey          = errors.New("map literal has duplicate keys; every key in a map literal must be unique")
	ErrMapKeyNotLiteral         = errors.New("map key must be a literal or a parenthesised expression")
	ErrMapNestedAssignment      = errors.New("can't assign through a map lookup; read the value, change it, then set it back")
	ErrEnumNoCases              = errors.New("enum has no cases; enums must have at least 1 case")
	ErrEnumDuplicateCase        = errors.New("enum has duplicate cases; every case in an enum must be unique")
	ErrEnumNoCase               = errors.New("enum does not have this case")
	ErrEnumMutable              = errors.New("enum type can't be mutable; mutability is set when declaring a variable")
	ErrMatchRedundantArm        = errors.New("match arm can never match; its case is already covered")
	ErrInvalidEscape            = errors.New("invalid escape sequence in string literal; valid escapes are \\n, \\r, \\t, \\\", \\\\, and \\%")
	ErrOperatorKindMismatch     = errors.New("operator kind mismatch")
	ErrUnknownTypeVar           = errors.New("unknown type variable; type variables can only be declared in a function signature")
	ErrCannotInferTypeVar       = errors.New("can't infer type variable; bind it with an argument or a typed context")
	ErrGenericFunctionValue     = errors.New("generic function can't be used as a value; it can only be called")
	ErrGenericFunctionMutable   = errors.New("generic function can't be mutable or reassigned")
	ErrGenericExtern            = errors.New("extern function can't be generic")
	ErrPolymorphicRecursion     = errors.New("generic function calls itself with different type variables")
	ErrTypeVarOperation         = errors.New("operation is not supported on a type variable; pass a helper function instead")
	ErrQBENotFound              = errors.New("qbe was not found on PATH; install qbe to build binaries")
	ErrCCNotFound               = errors.New("cc was not found on PATH; install a C compiler to build binaries")
	ErrBuildFailed              = errors.New("failed to build binary")
)

var (
	ErrSuccessPropagateOutsideFunction = errors.New("! is outside a function; ! can only return from a function")
	ErrSuccessPropagateResultKind      = errors.New("! is in a function whose result kind can't hold the returned value; the function must return a kind assignable to the value")
	ErrSuccessPropagateTypeVar         = errors.New("! operand is a generic type variable that could be an error; use a concrete type or a union with error")
)

var escapeDecodings = map[rune]rune{
	'n':  '\n',
	'r':  '\r',
	't':  '\t',
	'"':  '"',
	'\\': '\\',
	'%':  '%',
}

var stringEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`, "%(", `\%(`)

func DecodeEscape(r rune) (rune, bool) {
	decoded, ok := escapeDecodings[r]
	return decoded, ok
}

func EscapeString(s string) string {
	return stringEscaper.Replace(s)
}

type ParseError struct {
	Err error
}

type ProgramPanic struct {
	Message string
}

func (p ProgramPanic) Error() string {
	return "panic: " + p.Message
}

type ExternError struct {
	ID      int
	Message string
}

type UnionValue struct {
	Tag   int
	Value any
}

type MapValue struct {
	Keys    []any
	Values  []any
	Indexes map[string]int
}

func NewMapValue() MapValue {
	return MapValue{Keys: []any{}, Values: []any{}, Indexes: map[string]int{}}
}

func MapKey(key any) (string, bool) {
	switch k := key.(type) {
	case string:
		return "s" + strconv.Itoa(len(k)) + ":" + k, true
	case float64:
		if math.IsNaN(k) {
			return "", false
		}
		if k == 0 {
			k = 0
		}
		return "n" + strconv.FormatFloat(k, 'g', -1, 64) + ";", true
	case int:
		return "e" + strconv.Itoa(k) + ";", true
	case bool:
		if k {
			return "t", true
		}
		return "f", true
	case []any:
		encoded := "l" + strconv.Itoa(len(k)) + ":"
		for _, item := range k {
			itemKey, ok := MapKey(item)
			if !ok {
				return "", false
			}
			encoded += itemKey
		}
		return encoded, true
	case UnionValue:
		valueKey, ok := MapKey(k.Value)
		if !ok {
			return "", false
		}
		return "u" + strconv.Itoa(k.Tag) + ":" + valueKey, true
	case NoneValue:
		return "z", true
	}

	return "", false
}

func MapFind(m MapValue, key any) (int, bool) {
	encodedKey, ok := MapKey(key)
	if !ok {
		return 0, false
	}

	index, ok := m.Indexes[encodedKey]
	return index, ok
}

func MapSet(m MapValue, key any, value any) MapValue {
	encodedKey, ok := MapKey(key)
	if !ok {
		panic(ProgramPanic{Message: MapKeyNaN})
	}

	if index, ok := m.Indexes[encodedKey]; ok {
		m.Values[index] = value
		return m
	}

	m.Indexes[encodedKey] = len(m.Keys)
	m.Keys = append(m.Keys, key)
	m.Values = append(m.Values, value)
	return m
}

func DeepCopy(from any) any {
	switch f := from.(type) {
	case []any:
		if f == nil {
			return f
		}
		to := make([]any, len(f))
		for i := range len(f) {
			to[i] = DeepCopy(f[i])
		}
		return to
	case UnionValue:
		return UnionValue{Tag: f.Tag, Value: DeepCopy(f.Value)}
	case MapValue:
		to := MapValue{
			Keys:    DeepCopy(f.Keys).([]any),
			Values:  DeepCopy(f.Values).([]any),
			Indexes: make(map[string]int, len(f.Indexes)),
		}
		for encodedKey, index := range f.Indexes {
			to.Indexes[encodedKey] = index
		}
		return to
	default:
		return from
	}
}

type NoneValue struct{}

func DeepEqual(a, b any) bool {
	switch aTyped := a.(type) {
	case []any:
		bTyped, ok := b.([]any)
		if !ok || len(aTyped) != len(bTyped) {
			return false
		}
		for i := range len(aTyped) {
			if !DeepEqual(aTyped[i], bTyped[i]) {
				return false
			}
		}
		return true
	case UnionValue:
		bTyped, ok := b.(UnionValue)
		if !ok || aTyped.Tag != bTyped.Tag {
			return false
		}
		return DeepEqual(aTyped.Value, bTyped.Value)
	case MapValue:
		bTyped, ok := b.(MapValue)
		if !ok || len(aTyped.Keys) != len(bTyped.Keys) {
			return false
		}
		for i, key := range aTyped.Keys {
			index, ok := MapFind(bTyped, key)
			if !ok || !DeepEqual(aTyped.Values[i], bTyped.Values[index]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}
