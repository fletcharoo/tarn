package frontend

import (
	"strings"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

const (
	ExprType_Undefined = iota
	ExprType_BlockEval
	ExprType_BlockDefer
	ExprType_NumberLiteral
	ExprType_StringLiteral
	ExprType_BoolLiteralTrue
	ExprType_BoolLiteralFalse
	ExprType_Operation
	ExprType_VariableReturn
	ExprType_VariableAssign
	ExprType_ListLiteral
	ExprType_TupleLiteral
	ExprType_Index
	ExprType_IndexSet
	ExprType_Slice
	ExprType_Match
	ExprType_EachList
	ExprType_EachRange
	ExprType_While
	ExprType_RecordDefinition
	ExprType_RecordLiteral
	ExprType_FieldAccess
	ExprType_FieldSet
	ExprType_RecordWith
	ExprType_Call
	ExprType_MethodCall
	ExprType_MethodDefinition
	ExprType_Not
	ExprType_DestructureAssign
	ExprType_ErrorPropagate
	ExprType_Break
	ExprType_When
	ExprType_Extern
	ExprType_ExternError
	ExprType_UseModule
	ExprType_MapLiteral
	ExprType_EnumDefinition
	ExprType_Spawn
	ExprType_Lambda
)

type Expr interface {
	Type() int
	SourcePosition() shared.Position
}

func (BlockEval) Type() int         { return ExprType_BlockEval }
func (BlockDefer) Type() int        { return ExprType_BlockDefer }
func (NumberLiteral) Type() int     { return ExprType_NumberLiteral }
func (BoolLiteralTrue) Type() int   { return ExprType_BoolLiteralTrue }
func (BoolLiteralFalse) Type() int  { return ExprType_BoolLiteralFalse }
func (StringLiteral) Type() int     { return ExprType_StringLiteral }
func (Operation) Type() int         { return ExprType_Operation }
func (VariableReturn) Type() int    { return ExprType_VariableReturn }
func (VariableAssign) Type() int    { return ExprType_VariableAssign }
func (ListLiteral) Type() int       { return ExprType_ListLiteral }
func (TupleLiteral) Type() int      { return ExprType_TupleLiteral }
func (Index) Type() int             { return ExprType_Index }
func (IndexSet) Type() int          { return ExprType_IndexSet }
func (Slice) Type() int             { return ExprType_Slice }
func (Match) Type() int             { return ExprType_Match }
func (EachList) Type() int          { return ExprType_EachList }
func (EachRange) Type() int         { return ExprType_EachRange }
func (While) Type() int             { return ExprType_While }
func (RecordDefinition) Type() int  { return ExprType_RecordDefinition }
func (RecordLiteral) Type() int     { return ExprType_RecordLiteral }
func (FieldAccess) Type() int       { return ExprType_FieldAccess }
func (FieldSet) Type() int          { return ExprType_FieldSet }
func (RecordWith) Type() int        { return ExprType_RecordWith }
func (Call) Type() int              { return ExprType_Call }
func (MethodCall) Type() int        { return ExprType_MethodCall }
func (MethodDefinition) Type() int  { return ExprType_MethodDefinition }
func (Not) Type() int               { return ExprType_Not }
func (DestructureAssign) Type() int { return ExprType_DestructureAssign }
func (ErrorPropagate) Type() int    { return ExprType_ErrorPropagate }
func (Break) Type() int             { return ExprType_Break }
func (When) Type() int              { return ExprType_When }
func (ExternFunction) Type() int    { return ExprType_Extern }
func (ExternError) Type() int       { return ExprType_ExternError }
func (UseModule) Type() int         { return ExprType_UseModule }
func (MapLiteral) Type() int        { return ExprType_MapLiteral }
func (EnumDefinition) Type() int    { return ExprType_EnumDefinition }
func (Spawn) Type() int             { return ExprType_Spawn }
func (Lambda) Type() int            { return ExprType_Lambda }

type BlockEval struct {
	shared.Position
	Expressions []Expr
}

type BlockDefer struct {
	shared.Position
	Expressions []Expr
}

type Lambda struct {
	shared.Position
	Annotation TypeAnnotation
	Body       BlockDefer
}

type NumberLiteral struct {
	shared.Position
	Value float64
}

type StringLiteral struct {
	shared.Position
	Value string
}

type BoolLiteralTrue struct {
	shared.Position
}

type BoolLiteralFalse struct {
	shared.Position
}

type VariableReturn struct {
	shared.Position
	Label string
}

type VariableAssign struct {
	shared.Position
	Label      string
	Value      Expr
	Mutable    bool
	Public     bool
	Annotation *TypeAnnotation
}

type DestructureAssign struct {
	shared.Position
	Targets []DestructureTarget
	Value   Expr
}

type DestructureTarget struct {
	Label      string
	Field      *FieldAccess
	Mutable    bool
	Annotation *TypeAnnotation
}

type TypeAnnotation struct {
	Module  string
	Name    string
	Params  []TypeAnnotation
	Members []TypeAnnotation
	Inputs  []FunctionInput
	Outputs []TypeAnnotation
}

type FunctionInput struct {
	Name    string
	Mutable bool
	Type    TypeAnnotation
}

func (t TypeAnnotation) String() string {
	if len(t.Members) != 0 {
		members := make([]string, len(t.Members))
		for i, m := range t.Members {
			members[i] = m.String()
		}
		return strings.Join(members, " or ")
	}

	if len(t.Outputs) != 0 {
		inputs := make([]string, len(t.Inputs))
		for i, input := range t.Inputs {
			inputs[i] = input.Name + " " + input.Type.String()
		}
		joinedInputs := strings.Join(inputs, ", ")
		if joinedInputs != "" {
			joinedInputs += " "
		}
		outputs := make([]string, len(t.Outputs))
		for i, output := range t.Outputs {
			outputs[i] = output.String()
		}
		return t.Name + "<" + joinedInputs + "-> " + strings.Join(outputs, ", ") + ">"
	}

	name := t.Name
	if t.Module != "" {
		name = t.Module + "." + t.Name
	}

	if len(t.Params) == 0 {
		return name
	}

	params := make([]string, len(t.Params))
	for i, p := range t.Params {
		params[i] = p.String()
	}
	return name + "<" + strings.Join(params, ", ") + ">"
}

type Call struct {
	shared.Position
	Target Expr
	Args   []Expr
}

type MethodCall struct {
	shared.Position
	Receiver Expr
	Method   string
	Args     []Expr
}

type MethodDefinition struct {
	shared.Position
	Label      string
	Public     bool
	Annotation TypeAnnotation
	Body       BlockDefer
}

type ListLiteral struct {
	shared.Position
	Values []Expr
}

type MapLiteral struct {
	shared.Position
	Entries []MapEntry
}

type MapEntry struct {
	Key   Expr
	Value Expr
}

type TupleLiteral struct {
	shared.Position
	Values []Expr
}

type Index struct {
	shared.Position
	Target Expr
	Index  Expr
}

type Slice struct {
	shared.Position
	Target Expr
	From   Expr
	To     Expr
}

type IndexSet struct {
	shared.Position
	Target Expr
	Index  Expr
	Value  Expr
}

type Match struct {
	shared.Position
	Subject Expr
	Arms    []MatchArm
}

type MatchArm struct {
	shared.Position
	Default bool
	Pattern Expr
	Binding string
	Type    *TypeAnnotation
	Body    Expr
}

type EachList struct {
	shared.Position
	Index string
	Value string
	List  Expr
	Body  []Expr
}

type EachRange struct {
	shared.Position
	Value string
	From  Expr
	To    Expr
	Body  []Expr
}

type While struct {
	shared.Position
	Condition Expr
	Body      []Expr
}

type RecordDefinition struct {
	shared.Position
	Label  string
	Public bool
	Fields []RecordField
}

type EnumDefinition struct {
	shared.Position
	Label  string
	Public bool
	Cases  []string
}

type RecordField struct {
	shared.Position
	Name     string
	Type     TypeAnnotation
	Default  Expr
	Embedded bool
	Public   bool
}

type RecordLiteral struct {
	shared.Position
	Fields []RecordLiteralField
}

type RecordLiteralField struct {
	Name  string
	Value Expr
}

type FieldAccess struct {
	shared.Position
	Target Expr
	Field  string
}

type FieldSet struct {
	shared.Position
	Target Expr
	Field  string
	Value  Expr
}

type RecordWith struct {
	shared.Position
	Target Expr
	Fields []RecordWithField
}

type RecordWithField struct {
	Path  []string
	Value Expr
}

var validOperationSymbols map[tokenType]struct{} = map[tokenType]struct{}{
	TokenType_Plus:               {},
	TokenType_Hyphen:             {},
	TokenType_Asterisk:           {},
	TokenType_ForwardSlash:       {},
	TokenType_DoubleForwardSlash: {},
	TokenType_Percent:            {},
	TokenType_DoublePercent:      {},
	TokenType_Caret:              {},
	TokenType_Concat:             {},
	TokenType_DoubleEqual:        {},
	TokenType_NotEqual:           {},
	TokenType_LessThan:           {},
	TokenType_LessThanEqual:      {},
	TokenType_GreaterThan:        {},
	TokenType_GreaterThanEqual:   {},
	TokenType_And:                {},
	TokenType_Or:                 {},
}

type Operation struct {
	shared.Position
	OperatorType tokenType
	Left         Expr
	Right        Expr
}

type Not struct {
	shared.Position
	Value Expr
}

type ErrorPropagate struct {
	shared.Position
	Value Expr
}

type Break struct {
	shared.Position
}

type When struct {
	shared.Position
	Condition Expr
	Value     Expr
}

type Spawn struct {
	shared.Position
	Call Call
}

type ExternFunction struct {
	shared.Position
	Name string
}

type ExternError struct {
	shared.Position
	Name string
}

type UseModule struct {
	shared.Position
	Label string
	Path  string
}
