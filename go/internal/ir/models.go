package ir

import (
	"slices"
	"sync/atomic"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

// Instructions
type opcode int

const (
	Opcode_Undefined opcode = iota
	Opcode_Exit
	Opcode_Add
	Opcode_Subtract
	Opcode_Multiply
	Opcode_Divide
	Opcode_Remainder
	Opcode_Modulo
	Opcode_IntegerDivide
	Opcode_Power
	Opcode_Concat
	Opcode_Copy
	Opcode_ListNew
	Opcode_ListAdd
	Opcode_ListSet
	Opcode_ListGet
	Opcode_ListDel
	Opcode_ListSlice
	Opcode_StrGet
	Opcode_StrSet
	Opcode_StrSlice
	Opcode_TupleNew
	Opcode_TupleSet
	Opcode_TupleGet
	Opcode_UnionSet
	Opcode_UnionGet
	Opcode_UnionIs
	Opcode_Equal
	Opcode_NotEqual
	Opcode_LessThan
	Opcode_LessThanEqual
	Opcode_GreaterThan
	Opcode_GreaterThanEqual
	Opcode_Not
	Opcode_LineLabel
	Opcode_Jump
	Opcode_JumpIf
	Opcode_RecordNew
	Opcode_RecordSet
	Opcode_RecordGet
	Opcode_FunctionNew
	Opcode_Call
	Opcode_OuterGet
	Opcode_OuterSet
	Opcode_TailCall
	Opcode_Unreachable
	Opcode_ToString
	Opcode_ToNumber
	Opcode_Len
	Opcode_Panic
	Opcode_ErrorNew
	Opcode_ErrorConcat
	Opcode_ErrorIs
	Opcode_MapNew
	Opcode_MapSet
	Opcode_MapHas
	Opcode_MapGet
	Opcode_MapKeyAt
	Opcode_MapValueAt
	Opcode_Spawn
	Opcode_Wait
)

type Instruction struct {
	Type   opcode
	Param1 int
	Param2 int
	Param3 int
}

func makeInstruction(op opcode, param1, param2, param3 int) Instruction {
	return Instruction{
		Type:   op,
		Param1: param1,
		Param2: param2,
		Param3: param3,
	}
}

func MakeInstructionExit(param1 int) Instruction {
	return makeInstruction(Opcode_Exit, param1, 0, 0)
}

func MakeInstructionAdd(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Add, param1, param2, param3)
}

func MakeInstructionSubtract(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Subtract, param1, param2, param3)
}

func MakeInstructionMultiply(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Multiply, param1, param2, param3)
}

func MakeInstructionDivide(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Divide, param1, param2, param3)
}

func MakeInstructionRemainder(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Remainder, param1, param2, param3)
}

func MakeInstructionModulo(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Modulo, param1, param2, param3)
}

func MakeInstructionIntegerDivide(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_IntegerDivide, param1, param2, param3)
}

func MakeInstructionPower(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Power, param1, param2, param3)
}

func MakeInstructionConcat(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Concat, param1, param2, param3)
}

func MakeInstructionCopy(param1, param2 int) Instruction {
	return makeInstruction(Opcode_Copy, param1, param2, 0)
}

func MakeInstructionListNew(param1 int) Instruction {
	return makeInstruction(Opcode_ListNew, param1, 0, 0)
}

func MakeInstructionListAdd(param1, param2 int) Instruction {
	return makeInstruction(Opcode_ListAdd, param1, param2, 0)
}

func MakeInstructionListSet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ListSet, param1, param2, param3)
}

func MakeInstructionListGet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ListGet, param1, param2, param3)
}

func MakeInstructionStrGet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_StrGet, param1, param2, param3)
}

func MakeInstructionStrSet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_StrSet, param1, param2, param3)
}

func MakeInstructionStrSlice(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_StrSlice, param1, param2, param3)
}

func MakeInstructionListDel(param1, param2 int) Instruction {
	return makeInstruction(Opcode_ListDel, param1, param2, 0)
}

func MakeInstructionListSlice(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ListSlice, param1, param2, param3)
}

func MakeInstructionTupleNew(param1 int) Instruction {
	return makeInstruction(Opcode_TupleNew, param1, 0, 0)
}

func MakeInstructionTupleSet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_TupleSet, param1, param2, param3)
}

func MakeInstructionTupleGet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_TupleGet, param1, param2, param3)
}

func MakeInstructionUnionSet(param1, param2 int) Instruction {
	return makeInstruction(Opcode_UnionSet, param1, param2, 0)
}

func MakeInstructionUnionGet(param1, param2 int) Instruction {
	return makeInstruction(Opcode_UnionGet, param1, param2, 0)
}

func MakeInstructionUnionIs(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_UnionIs, param1, param2, param3)
}

func MakeInstructionEqual(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Equal, param1, param2, param3)
}

func MakeInstructionNotEqual(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_NotEqual, param1, param2, param3)
}

func MakeInstructionLessThan(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_LessThan, param1, param2, param3)
}

func MakeInstructionLessThanEqual(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_LessThanEqual, param1, param2, param3)
}

func MakeInstructionGreaterThan(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_GreaterThan, param1, param2, param3)
}

func MakeInstructionGreaterThanEqual(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_GreaterThanEqual, param1, param2, param3)
}

func MakeInstructionNot(param1, param2 int) Instruction {
	return makeInstruction(Opcode_Not, param1, param2, 0)
}

func MakeInstructionLineLabel(param1 int) Instruction {
	return makeInstruction(Opcode_LineLabel, param1, 0, 0)
}

func MakeInstructionJump(param1 int) Instruction {
	return makeInstruction(Opcode_Jump, param1, 0, 0)
}

func MakeInstructionJumpIf(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_JumpIf, param1, param2, param3)
}

func MakeInstructionRecordNew(param1 int) Instruction {
	return makeInstruction(Opcode_RecordNew, param1, 0, 0)
}

func MakeInstructionRecordSet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_RecordSet, param1, param2, param3)
}

func MakeInstructionRecordGet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_RecordGet, param1, param2, param3)
}

func MakeInstructionFunctionNew(param1, param2 int) Instruction {
	return makeInstruction(Opcode_FunctionNew, param1, param2, 0)
}

func MakeInstructionCall(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Call, param1, param2, param3)
}

func MakeInstructionOuterGet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_OuterGet, param1, param2, param3)
}

func MakeInstructionOuterSet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_OuterSet, param1, param2, param3)
}

func MakeInstructionTailCall(param1, param2 int) Instruction {
	return makeInstruction(Opcode_TailCall, param1, param2, 0)
}

func MakeInstructionUnreachable() Instruction {
	return makeInstruction(Opcode_Unreachable, 0, 0, 0)
}

func MakeInstructionToString(param1, param2 int) Instruction {
	return makeInstruction(Opcode_ToString, param1, param2, 0)
}

func MakeInstructionToNumber(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ToNumber, param1, param2, param3)
}

func MakeInstructionLen(param1, param2 int) Instruction {
	return makeInstruction(Opcode_Len, param1, param2, 0)
}

func MakeInstructionPanic(param1 int) Instruction {
	return makeInstruction(Opcode_Panic, param1, 0, 0)
}

func MakeInstructionErrorNew(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ErrorNew, param1, param2, param3)
}

func MakeInstructionErrorConcat(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ErrorConcat, param1, param2, param3)
}

func MakeInstructionErrorIs(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_ErrorIs, param1, param2, param3)
}

func MakeInstructionMapNew(param1 int) Instruction {
	return makeInstruction(Opcode_MapNew, param1, 0, 0)
}

func MakeInstructionMapSet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_MapSet, param1, param2, param3)
}

func MakeInstructionMapHas(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_MapHas, param1, param2, param3)
}

func MakeInstructionMapGet(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_MapGet, param1, param2, param3)
}

func MakeInstructionMapKeyAt(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_MapKeyAt, param1, param2, param3)
}

func MakeInstructionMapValueAt(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_MapValueAt, param1, param2, param3)
}

func MakeInstructionSpawn(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Spawn, param1, param2, param3)
}

func MakeInstructionWait(param1, param2 int) Instruction {
	return makeInstruction(Opcode_Wait, param1, param2, 0)
}

// Values
type kindType int

const (
	Kind_Undefined kindType = iota
	Kind_String
	Kind_Number
	Kind_Bool
	Kind_List
	Kind_Tuple
	Kind_Union
	Kind_Record
	Kind_Function
	Kind_Error
	Kind_Map
	Kind_Enum
	Kind_None
	Kind_Routine
)

type KindInfo struct {
	KindType  kindType
	KindName  string
	FieldName string
	Params    []KindInfo
	// Module is the module that declares a record type, "" for the entry file.
	Module string
	// FieldOwner is the module that declared this record field. It differs
	// from the record's Module when the field was copied in by "embed".
	FieldOwner string
	// Public marks a record field as accessible outside its owner. Only the
	// front end uses it; it isn't part of a kind's identity.
	Public bool
}

type recordPair [2]*KindInfo

func recordIdentity(kind KindInfo) *KindInfo {
	if kind.KindType != Kind_Record || len(kind.Params) == 0 {
		return nil
	}

	return &kind.Params[0]
}

func IsSameKind(k1, k2 KindInfo) bool {
	return isSameKind(k1, k2, make(map[recordPair]bool))
}

func isSameKind(k1, k2 KindInfo, comparing map[recordPair]bool) bool {
	if k1.KindType != k2.KindType {
		return false
	}

	if k1.KindName != k2.KindName || k1.Module != k2.Module {
		return false
	}

	if len(k1.Params) != len(k2.Params) {
		return false
	}

	pair := recordPair{recordIdentity(k1), recordIdentity(k2)}
	if pair[0] != nil {
		if comparing[pair] {
			return true
		}
		comparing[pair] = true
	}

	for i := range len(k1.Params) {
		if k1.Params[i].FieldName != k2.Params[i].FieldName || k1.Params[i].FieldOwner != k2.Params[i].FieldOwner {
			return false
		}

		if !isSameKind(k1.Params[i], k2.Params[i], comparing) {
			return false
		}
	}

	return true
}

func MakeKindString() KindInfo {
	return KindInfo{
		KindType: Kind_String,
	}
}

func MakeKindNumber() KindInfo {
	return KindInfo{
		KindType: Kind_Number,
	}
}

func MakeKindBool() KindInfo {
	return KindInfo{
		KindType: Kind_Bool,
	}
}

func MakeKindList(subKind KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_List,
		Params:   []KindInfo{subKind},
	}
}

func MakeKindTuple(subKinds []KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_Tuple,
		Params:   subKinds,
	}
}

func MakeKindUnion(memberKinds []KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_Union,
		Params:   memberKinds,
	}
}

func MakeKindRecord(kindName string, fields []KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_Record,
		KindName: kindName,
		Params:   fields,
	}
}

func MakeKindFunction(paramAndResultKinds []KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_Function,
		Params:   paramAndResultKinds,
	}
}

func MakeKindError() KindInfo {
	return KindInfo{
		KindType: Kind_Error,
	}
}

func MakeKindMap(keyKind, valueKind KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_Map,
		Params:   []KindInfo{keyKind, valueKind},
	}
}

func MakeKindNone() KindInfo {
	return KindInfo{
		KindType: Kind_None,
	}
}

func MakeKindRoutine(resultKind KindInfo) KindInfo {
	return KindInfo{
		KindType: Kind_Routine,
		Params:   []KindInfo{resultKind},
	}
}

func WaitedKind(kind KindInfo) KindInfo {
	switch kind.KindType {
	case Kind_Routine:
		return kind.Params[0]
	case Kind_List, Kind_Map, Kind_Tuple:
		params := make([]KindInfo, len(kind.Params))
		for i, param := range kind.Params {
			params[i] = WaitedKind(param)
		}
		return KindInfo{KindType: kind.KindType, Params: params}
	case Kind_Union:
		members := make([]KindInfo, 0, len(kind.Params))
		for _, member := range kind.Params {
			waitedMember := WaitedKind(member)
			waitedMembers := []KindInfo{waitedMember}
			if waitedMember.KindType == Kind_Union {
				waitedMembers = waitedMember.Params
			}
			for _, waitedMember := range waitedMembers {
				if !slices.ContainsFunc(members, func(m KindInfo) bool { return isSameKindUnordered(m, waitedMember) }) {
					members = append(members, waitedMember)
				}
			}
		}
		if len(members) == 1 {
			return members[0]
		}
		return MakeKindUnion(members)
	}
	return kind
}

func IsWaitedKind(waited, source KindInfo) bool {
	return isSameKindUnordered(waited, WaitedKind(source))
}

func isSameKindUnordered(k1, k2 KindInfo) bool {
	switch k1.KindType {
	case Kind_Union, Kind_List, Kind_Map, Kind_Tuple, Kind_Routine:
		if k1.KindType != k2.KindType || len(k1.Params) != len(k2.Params) {
			return false
		}
	default:
		return IsSameKind(k1, k2)
	}

	if k1.KindType == Kind_Union {
		for _, member := range k1.Params {
			if !slices.ContainsFunc(k2.Params, func(other KindInfo) bool { return isSameKindUnordered(member, other) }) {
				return false
			}
		}
		return true
	}

	for i := range k1.Params {
		if !isSameKindUnordered(k1.Params[i], k2.Params[i]) {
			return false
		}
	}
	return true
}

func unorderedUnionMemberIndex(unionKind, memberKind KindInfo) int {
	return slices.IndexFunc(unionKind.Params, func(member KindInfo) bool { return isSameKindUnordered(member, memberKind) })
}

func MakeKindEnum(kindName string, caseNames []string) KindInfo {
	cases := make([]KindInfo, len(caseNames))
	for i, caseName := range caseNames {
		cases[i] = KindInfo{FieldName: caseName}
	}

	return KindInfo{
		KindType: Kind_Enum,
		KindName: kindName,
		Params:   cases,
	}
}

func IsValidMapKeyKind(kind KindInfo) bool {
	return isValidMapKeyKind(kind, make(map[*KindInfo]bool))
}

func isValidMapKeyKind(kind KindInfo, checking map[*KindInfo]bool) bool {
	switch kind.KindType {
	case Kind_Function, Kind_Error, Kind_Map, Kind_Routine:
		return false
	}

	if identity := recordIdentity(kind); identity != nil {
		if checking[identity] {
			return true
		}
		checking[identity] = true
	}

	for _, param := range kind.Params {
		if !isValidMapKeyKind(param, checking) {
			return false
		}
	}

	return true
}

func RecordFieldIndex(recordKind KindInfo, fieldName string) int {
	for i, field := range recordKind.Params {
		if field.FieldName == fieldName {
			return i
		}
	}

	return -1
}

func EnumCaseIndex(enumKind KindInfo, caseName string) int {
	for i, enumCase := range enumKind.Params {
		if enumCase.FieldName == caseName {
			return i
		}
	}

	return -1
}

func UnionMemberIndex(unionKind, memberKind KindInfo) int {
	for i, kind := range unionKind.Params {
		if IsSameKind(kind, memberKind) {
			return i
		}
	}

	return -1
}

type Value struct {
	Kind  KindInfo
	Value any
}

func IsSameValue(v1, v2 Value) bool {
	if !IsSameKind(v1.Kind, v2.Kind) {
		return false
	}

	switch v1.Kind.KindType {
	case Kind_String:
		str1, ok := v1.Value.(string)
		if !ok {
			return false
		}

		str2, ok := v2.Value.(string)
		if !ok {
			return false
		}

		return str1 == str2
	case Kind_Number:
		str1, ok := v1.Value.(float64)
		if !ok {
			return false
		}

		str2, ok := v2.Value.(float64)
		if !ok {
			return false
		}

		return str1 == str2
	case Kind_Bool:
		bool1, ok := v1.Value.(bool)
		if !ok {
			return false
		}

		bool2, ok := v2.Value.(bool)
		if !ok {
			return false
		}

		return bool1 == bool2
	case Kind_List:
		// TODO
	case Kind_Tuple:
		// TODO
	case Kind_Record:
		// TODO
	case Kind_Function:
		// TODO
	}

	return true
}

func MakeValueString(value string) Value {
	return Value{
		Kind:  MakeKindString(),
		Value: value,
	}
}

func MakeValueNumber(value float64) Value {
	return Value{
		Kind:  MakeKindNumber(),
		Value: value,
	}
}

func MakeValueBool(value bool) Value {
	return Value{
		Kind:  MakeKindBool(),
		Value: value,
	}
}

func MakeValueList(subKind KindInfo, value []any) Value {
	return Value{
		Kind:  MakeKindList(subKind),
		Value: value,
	}
}

func MakeValueTuple(subKinds []KindInfo, value []any) Value {
	return Value{
		Kind:  MakeKindTuple(subKinds),
		Value: value,
	}
}

func MakeValueUnion(memberKinds []KindInfo, value shared.UnionValue) Value {
	return Value{
		Kind:  MakeKindUnion(memberKinds),
		Value: value,
	}
}

func MakeValueRecord(recordKind KindInfo, value []any) Value {
	return Value{
		Kind:  recordKind,
		Value: value,
	}
}

func MakeValueError(value []any) Value {
	return Value{
		Kind:  MakeKindError(),
		Value: value,
	}
}

func MakeValueMap(keyKind, valueKind KindInfo, value shared.MapValue) Value {
	return Value{
		Kind:  MakeKindMap(keyKind, valueKind),
		Value: value,
	}
}

func MakeValueEnum(enumKind KindInfo, caseIndex int) Value {
	return Value{
		Kind:  enumKind,
		Value: caseIndex,
	}
}

func MakeValueNone() Value {
	return Value{
		Kind:  MakeKindNone(),
		Value: shared.NoneValue{},
	}
}

type FunctionValue struct {
	BlockID int
	Env     *frame
}

type RoutineValue struct {
	done       chan struct{}
	result     any
	panicValue any
}

func MakeValueFunction(functionKind KindInfo) Value {
	return Value{
		Kind:  functionKind,
		Value: nil,
	}
}

type ExternFunction struct {
	Kind KindInfo
	Call func(arg any) any
}

// Blocks
type BlockInfo struct {
	BlockID      int
	ResultKind   KindInfo
	HasParam     bool
	ParamKind    KindInfo
	HasParent    bool
	ParentID     int
	IsExtern     bool
	ExternName   string
	ExternCall   func(arg any) any
	Instructions Instructions
	Registers    []Value
	Declarations []Value
	LineLabels   []int
}

type Instructions []Instruction

func (i *Instructions) Add(instr Instruction) int {
	r := len(*i)
	*i = append(*i, instr)
	return r
}

// Program
type Program struct {
	Blocks     []BlockInfo
	concurrent *atomic.Bool
}
