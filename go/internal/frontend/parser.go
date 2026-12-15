package frontend

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

// Tarn Grammar

// program    = statements EOF
// statements = NEWLINE? ( statement ( separator statement )* NEWLINE? )?
// separator  = NEWLINE | ";"
// statement  = recordDef
//            | enumDef
//            | destructure
//            | LABEL "=" "use" STRING
//            | expression ( "public"? "mutable"? type? "=" ( "extern" STRING | expression ) | "public"? "mutable"? type )?
// destructure = target ( "," target )+ "=" expression
// target     = "_" | LABEL "mutable"? type?
// recordDef  = LABEL "public"? "record" "=" "[" NEWLINE? ( ( "embed" typeName | LABEL type ( "=" expression )? ) NEWLINE? )+ "]"
// enumDef    = LABEL "public"? "enum" "=" "[" NEWLINE? ( LABEL NEWLINE? )+ "]"
// expression = unary ( operator unary )*
// unary      = "not" unary | "spawn" postfix | postfix
// postfix    = base ( ".(" expression ")" | "." LABEL | "with" withFields | "(" NEWLINE? args? ")" | ":" pipeTarget )*
// pipeTarget = "match" "[" NEWLINE? valueArm ( NEWLINE valueArm )* NEWLINE? "]"
//            | "each" binding "," binding "[" statements "]"
//            | base ( ".(" expression ")" | "." LABEL | "(" NEWLINE? args? ")" )*
// args       = expression NEWLINE? ( "," NEWLINE? expression NEWLINE? )*
// withFields = "{" NEWLINE? path "=" expression NEWLINE? ( "," NEWLINE? path "=" expression NEWLINE? )* "}"
// path       = LABEL ( "." LABEL )*
// base       = NUMBER | STRING | "true" | "false" | LABEL
//            | "(" statements ")"
//            | "(" NEWLINE? expression "," NEWLINE? ")"
//            | "(" NEWLINE? expression ( "," NEWLINE? expression NEWLINE? )+ ")"
//            | "[" statements "]"
//            | "{" NEWLINE? expression NEWLINE? ( "," NEWLINE? expression NEWLINE? )* "}"
//            | "{" NEWLINE? LABEL "=" expression NEWLINE? ( "," NEWLINE? LABEL "=" expression NEWLINE? )* "}"
//            | match
//            | each
//            | "break"
//            | interpolation
// interpolation = STRING_PART NEWLINE? expression NEWLINE? ( STRING_PART NEWLINE? expression NEWLINE? )* STRING_END
// match      = "match" expression "[" NEWLINE? valueArm ( NEWLINE valueArm )* NEWLINE? "]"
//            | "match" "[" NEWLINE? guardArm ( NEWLINE guardArm )* NEWLINE? "]"
// valueArm   = ( "_" | NUMBER | STRING | "true" | "false" | LABEL type | LABEL "." LABEL ( "." LABEL )? ) expression
// guardArm   = ( "_" | expression ) expression
// each       = "each" binding "," binding "in" expression "[" statements "]"
//            | "each" binding "in" expression "to" expression "[" statements "]"
// binding    = LABEL | "_"
// type       = simpleType ( "or" simpleType )*
// simpleType = "function" "<" ( LABEL "mutable"? type ( "," LABEL "mutable"? type )* )? "->" type ( "," type )* ">"
//            | typeName ( "<" type ( "," type )* ">" )?
// typeName   = LABEL ( "." LABEL )?
// operator   = "+" | "-" | "*" | "/" | "//" | "^" | ".." | "==" | "!=" | "<" | "<=" | ">" | ">=" | "and" | "or"

// NEWLINE is one or more consecutive line breaks.
// NUMBER may start with "-" directly followed by a digit. Directly after an operand, a "-" NUMBER is the "-" operator then the positive NUMBER, so "x -1" subtracts.
// "%(" in a string splits it into STRING_PART, expression and STRING_END, and "a%(x)b" is "a" .. tostring(x) .. "b".
// Operators have no precedence; they apply left to right.
// "not" applies only to the unary after it, so "not a == b" is "(not a) == b".
// "==" and "!=" deeply compare two values of the same kind. A value containing a function can't be compared.
// "<", "<=", ">" and ">=" compare two numbers.
// "and" and "or" take two bools and short-circuit: the right side is only evaluated if the left side doesn't decide the result.
// "or" within a type joins a union; elsewhere it's an operator.
// Statements must end with a NEWLINE, or its block's close token.
// A ";" must be followed by another statement on the same line.
// "(" is a tuple only if its first expression is directly followed by ",", else a block.
// "(" directly after a postfix on the same line is a call, not a tuple or block.
// ":" passes the expression before it as the first arg of the last call in pipeTarget, so "x:f(y).z" is "f(x, y).z". A pipeTarget must contain a call, or be a "match" or "each".
// ":" "match" uses the piped expression as the match subject, so "x:match [...]" is "match x [...]".
// ":" "each" iterates over the piped list or string, so "l:each i, v [...]" is "each i, v in l [...]".
// A NEWLINE directly before ":" is ignored, so a pipe chain can continue on the next line.
// "match" directly followed by "[" has no subject; its arms are bool guards.
// "match" followed by an expression compares the subject against each valueArm's literal.
// A "LABEL type" valueArm matches when the subject is of that type, binding it to LABEL in the arm's expression.
// "_" is its own token, never a LABEL. In a match it matches anything and must be the last arm. In an each it ignores the binding.
// "each" over a list or string binds the index then the value; a string's value is a 1-code-point string. "each" over a range binds each number from the first expression to the second, inclusive.
// "break" exits the innermost "each" in the same function; the "each" evaluates to its last completed iteration's body value, or none.
// "mutable" and type are only valid when assigning to a LABEL. A ">=" closing a type is read as ">" "=".
// A type without "=" declares a new LABEL holding the type's zero value.
// A function type names each input; names must be unique and don't affect the type. A function type must have at least 1 output.
// "public" marks a declaration as reachable from files that import its module. It's only valid at the top level of a module file, and can't be used with "mutable".
// "use" STRING imports the module file STRING + ".tarn", relative to the folder of the file containing it. Each file is its own module.
// "use" statements must come before every other statement at the top level of a file. Each file lists its own "use" statements.
// A module file's top level can only declare: variables, functions, errors, externs, records, enums, destructures, and "use".
// A typeName "mod.name" is the public type "name" of the module imported as "mod". "mod.name" in an expression is the module's public value "name".
// An enumDef defines an enum type named LABEL whose cases are the LABELs in its brackets. Cases are unique and the enum can't be "mutable".
// "enum.case" in an expression is that enum case; "mod.enum.case" is a case of the public enum "enum" of module "mod".
// A "LABEL.LABEL" valueArm matches when the subject equals that enum case. A match on an enum must cover every case or end in "_", and can't repeat a case or end in "_" once every case is covered.
// A label names either a type or a variable, never both.
// "extern" STRING is only valid as the value of a LABEL declared with a function type or error. STRING names the host function or error it refers to.
// A recordDef defines a record type named LABEL. Neither it nor its fields can be "mutable"; mutability is set when declaring a variable.
// A recordDef field's default is evaluated once where the record is defined.
// A recordDef "embed" copies the named record's fields and defaults into the record where it appears. The copy is flat: there is no nested field, and the records are unrelated types.
// A field name can't repeat across a recordDef's own and "embed" fields.
// A destructure assigns each value of a tuple to its target in order. The tuple's length must equal the number of targets.
// A destructure LABEL target follows the same rules as assigning to a LABEL. A "_" target skips its value. A LABEL can't repeat across targets.
// A destructure evaluates its expression before assigning any target, so "a, b = (b, a)" swaps the values.
// The first statement of a "(" block can't be a destructure whose first target is "_" or a bare LABEL, as it's read as a tuple.
// "{" is a record literal only if its first LABEL is directly followed by "=", else a list. A record literal's type comes from what it is assigned to.
// "with" copies a record then sets each path on the copy, leaving the original unchanged. The record doesn't need to be "mutable".
// A "with" path reaches nested record fields with ".". Values are evaluated in order and see the original record. A path can't repeat or overlap another path.

func Parse(l *Lexer) (program BlockEval, err error) {
	p := &Parser{
		lexer: l,
	}

	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(shared.ParseError)
			if !ok {
				panic(r)
			}

			err = pe.Err
		}
	}()

	return p.parseProgram(), nil
}

func ParseType(l *Lexer) (t TypeAnnotation, err error) {
	p := &Parser{
		lexer: l,
	}

	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(shared.ParseError)
			if !ok {
				panic(r)
			}

			err = pe.Err
		}
	}()

	t = p.parseType()
	p.expect(TokenType_EOF, shared.ErrUnexpectedToken)
	return t, nil
}

type Parser struct {
	lexer  *Lexer
	buffer *Token
}

func (p *Parser) parseProgram() BlockEval {
	return BlockEval{
		Expressions: p.parseStatements(TokenType_EOF),
	}
}

func (p *Parser) parseStatements(closer tokenType) []Expr {
	var statements []Expr
	p.skipNewlines()
	for !p.match(closer) {
		if p.check(TokenType_EOF) || p.check(TokenType_CloseParan) || p.check(TokenType_CloseBracket) {
			p.fail(shared.ErrMissingBlockCloseToken, closer.String())
		}
		statements = append(statements, p.parseStatement())
		p.endStatement()
	}

	return statements
}

func (p *Parser) endStatement() {
	if p.match(TokenType_Newline) {
		return
	}

	if p.match(TokenType_Semicolon) {
		if p.check(TokenType_Newline) || p.check(TokenType_EOF) || p.check(TokenType_CloseParan) || p.check(TokenType_CloseBracket) {
			p.fail(shared.ErrUnexpectedToken, fmt.Sprintf("expected statement after %s, got %s", TokenType_Semicolon.String(), p.peek().Type.String()))
		}
		return
	}

	if p.check(TokenType_EOF) || p.check(TokenType_CloseParan) || p.check(TokenType_CloseBracket) {
		return
	}

	p.fail(shared.ErrUnexpectedToken, fmt.Sprintf("expected %s or %s after statement, got %s", TokenType_Newline.String(), TokenType_Semicolon.String(), p.peek().Type.String()))
}

func (p *Parser) parseStatement() Expr {
	if p.match(TokenType_Underscore) {
		return p.parseDestructure(DestructureTarget{Label: "_"})
	}

	return p.finishStatement(p.parseExpression())
}

func (p *Parser) finishStatement(target Expr) Expr {
	public := p.match(TokenType_Public)
	mutable := p.match(TokenType_Mutable)
	if public && mutable {
		p.fail(shared.ErrPublicMutable, target)
	}

	var annotation *TypeAnnotation
	if p.check(TokenType_Label) {
		t := p.parseType()
		annotation = &t
	}

	if p.check(TokenType_Comma) {
		if public {
			p.fail(shared.ErrInvalidAssignment, target)
		}
		return p.parseDestructure(p.destructureTarget(target, mutable, annotation))
	}

	if annotation != nil && isRecordAnnotation(*annotation) {
		return p.parseRecordDefinition(target, mutable, public)
	}

	if annotation != nil && isEnumAnnotation(*annotation) {
		return p.parseEnumDefinition(target, mutable, public)
	}

	if annotation != nil && !p.check(TokenType_Equal) {
		return p.parseDeclaration(target, mutable, public, annotation)
	}

	if mutable || public || annotation != nil {
		p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
		return p.parseAssignment(target, mutable, public, annotation)
	}

	if p.match(TokenType_Equal) {
		return p.parseAssignment(target, false, false, nil)
	}

	return target
}

func (p *Parser) parseType() TypeAnnotation {
	first := p.parseSingleType()
	if !p.check(TokenType_Or) {
		return first
	}

	members := []TypeAnnotation{first}
	for p.match(TokenType_Or) {
		members = append(members, p.parseSingleType())
	}

	return TypeAnnotation{
		Members: members,
	}
}

func (p *Parser) parseSingleType() TypeAnnotation {
	t := p.parseTypeName()
	if t.Name == "function" && t.Module == "" {
		p.expect(TokenType_LessThan, shared.ErrUnexpectedToken)
		t.Inputs = p.parseFunctionInputs()
		p.expect(TokenType_Arrow, shared.ErrUnexpectedToken)
		t.Outputs = p.parseFunctionOutputs()
		p.closeTypeParams()
		return t
	}

	if !p.match(TokenType_LessThan) {
		return t
	}

	t.Params = append(t.Params, p.parseType())
	for p.match(TokenType_Comma) {
		t.Params = append(t.Params, p.parseType())
	}

	p.closeTypeParams()
	return t
}

func (p *Parser) parseTypeName() TypeAnnotation {
	if p.match(TokenType_Asterisk) {
		return TypeAnnotation{
			Name: "*" + p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value,
		}
	}

	t := TypeAnnotation{
		Name: p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value,
	}

	if p.match(TokenType_Period) {
		t.Module = t.Name
		t.Name = p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
	}

	return t
}

func (p *Parser) closeTypeParams() {
	if p.check(TokenType_GreaterThanEqual) {
		p.buffer = &Token{Type: TokenType_Equal}
		return
	}

	p.expect(TokenType_GreaterThan, shared.ErrUnexpectedToken)
}

func (p *Parser) parseFunctionInputs() []FunctionInput {
	var inputs []FunctionInput
	for !p.check(TokenType_Arrow) {
		if len(inputs) > 0 {
			p.expect(TokenType_Comma, shared.ErrUnexpectedToken)
		}

		name := p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
		if slices.ContainsFunc(inputs, func(input FunctionInput) bool { return input.Name == name }) {
			p.fail(shared.ErrFunctionDuplicateParam, name)
		}

		inputs = append(inputs, FunctionInput{
			Name:    name,
			Mutable: p.match(TokenType_Mutable),
			Type:    p.parseType(),
		})
	}

	return inputs
}

func (p *Parser) parseFunctionOutputs() []TypeAnnotation {
	if p.check(TokenType_GreaterThan) || p.check(TokenType_GreaterThanEqual) {
		p.fail(shared.ErrFunctionNoOutput)
	}

	outputs := []TypeAnnotation{p.parseType()}
	for p.match(TokenType_Comma) {
		outputs = append(outputs, p.parseType())
	}

	return outputs
}

func isRecordAnnotation(t TypeAnnotation) bool {
	return t.Name == "record" && len(t.Params) == 0 && len(t.Members) == 0
}

func (p *Parser) parseRecordDefinition(target Expr, mutable bool, public bool) Expr {
	if mutable {
		p.fail(shared.ErrRecordMutable)
	}

	variable, ok := target.(VariableReturn)
	if !ok {
		p.fail(shared.ErrInvalidAssignment, target)
	}

	p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
	p.expect(TokenType_OpenBracket, shared.ErrUnexpectedToken)
	return RecordDefinition{
		Label:  variable.Label,
		Public: public,
		Fields: p.parseRecordFields(),
	}
}

func (p *Parser) parseRecordFields() []RecordField {
	var fields []RecordField
	p.skipNewlines()
	for !p.match(TokenType_CloseBracket) {
		if p.match(TokenType_Embed) {
			fields = append(fields, RecordField{
				Type:     p.parseTypeName(),
				Embedded: true,
			})
			p.skipNewlines()
			continue
		}

		name := p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
		if p.check(TokenType_Mutable) {
			p.fail(shared.ErrRecordFieldMutable, name)
		}

		if slices.ContainsFunc(fields, func(field RecordField) bool { return field.Name == name }) {
			p.fail(shared.ErrRecordDuplicateField, name)
		}

		field := RecordField{
			Name: name,
			Type: p.parseType(),
		}
		if p.match(TokenType_Equal) {
			field.Default = p.parseExpression()
		}

		fields = append(fields, field)
		p.skipNewlines()
	}

	if len(fields) == 0 {
		p.fail(shared.ErrRecordNoFields)
	}

	return fields
}

func isEnumAnnotation(t TypeAnnotation) bool {
	return t.Name == "enum" && len(t.Params) == 0 && len(t.Members) == 0
}

func (p *Parser) parseEnumDefinition(target Expr, mutable bool, public bool) Expr {
	if mutable {
		p.fail(shared.ErrEnumMutable)
	}

	variable, ok := target.(VariableReturn)
	if !ok {
		p.fail(shared.ErrInvalidAssignment, target)
	}

	p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
	p.expect(TokenType_OpenBracket, shared.ErrUnexpectedToken)
	var cases []string
	p.skipNewlines()
	for !p.match(TokenType_CloseBracket) {
		caseName := p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
		if slices.Contains(cases, caseName) {
			p.fail(shared.ErrEnumDuplicateCase, caseName)
		}
		cases = append(cases, caseName)
		p.skipNewlines()
	}

	if len(cases) == 0 {
		p.fail(shared.ErrEnumNoCases)
	}

	return EnumDefinition{
		Label:  variable.Label,
		Public: public,
		Cases:  cases,
	}
}

func (p *Parser) parseDeclaration(target Expr, mutable bool, public bool, annotation *TypeAnnotation) Expr {
	variable, ok := target.(VariableReturn)
	if !ok {
		p.fail(shared.ErrInvalidAssignment, target)
	}

	return VariableAssign{
		Label:      variable.Label,
		Mutable:    mutable,
		Public:     public,
		Annotation: annotation,
	}
}

func (p *Parser) parseAssignment(target Expr, mutable bool, public bool, annotation *TypeAnnotation) Expr {
	if p.match(TokenType_Extern) {
		return p.parseExternAssignment(target, mutable, public, annotation)
	}

	if p.match(TokenType_Use) {
		return p.parseUse(target, mutable || public || annotation != nil)
	}

	value := p.parseExpression()
	switch t := target.(type) {
	case VariableReturn:
		return VariableAssign{
			Label:      t.Label,
			Value:      value,
			Mutable:    mutable,
			Public:     public,
			Annotation: annotation,
		}
	case Index:
		if mutable || public || annotation != nil {
			p.fail(shared.ErrInvalidAssignment, target, t)
		}
		return IndexSet{
			Target: t.Target,
			Index:  t.Index,
			Value:  value,
		}
	case FieldAccess:
		if mutable || public || annotation != nil {
			p.fail(shared.ErrInvalidAssignment, target, t)
		}
		return FieldSet{
			Target: t.Target,
			Field:  t.Field,
			Value:  value,
		}
	}

	p.fail(shared.ErrInvalidAssignment, target)
	return nil
}

func (p *Parser) parseUse(target Expr, hasModifiers bool) Expr {
	variable, ok := target.(VariableReturn)
	if !ok || hasModifiers {
		p.fail(shared.ErrInvalidAssignment, target)
	}

	return UseModule{
		Label: variable.Label,
		Path:  p.expect(TokenType_StringLiteral, shared.ErrUnexpectedToken).Value,
	}
}

func (p *Parser) parseExternAssignment(target Expr, mutable bool, public bool, annotation *TypeAnnotation) Expr {
	variable, ok := target.(VariableReturn)
	if !ok || annotation == nil || (len(annotation.Outputs) == 0 && !isErrorAnnotation(*annotation)) {
		p.fail(shared.ErrExternInvalidType, target)
	}

	name := p.expect(TokenType_StringLiteral, shared.ErrUnexpectedToken).Value
	var value Expr = ExternFunction{Name: name}
	if isErrorAnnotation(*annotation) {
		value = ExternError{Name: name}
	}

	return VariableAssign{
		Label:      variable.Label,
		Value:      value,
		Mutable:    mutable,
		Public:     public,
		Annotation: annotation,
	}
}

func isErrorAnnotation(annotation TypeAnnotation) bool {
	return annotation.Name == "error" && len(annotation.Params) == 0 && len(annotation.Members) == 0 &&
		len(annotation.Inputs) == 0 && len(annotation.Outputs) == 0
}

func (p *Parser) parseDestructure(first DestructureTarget) Expr {
	targets := []DestructureTarget{first}
	p.expect(TokenType_Comma, shared.ErrUnexpectedToken)
	for {
		target := p.parseDestructureTarget()
		if target.Label != "_" && slices.ContainsFunc(targets, func(t DestructureTarget) bool { return t.Label == target.Label }) {
			p.fail(shared.ErrDestructureDuplicate, target.Label)
		}

		targets = append(targets, target)
		if !p.match(TokenType_Comma) {
			break
		}
	}

	p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
	return DestructureAssign{
		Targets: targets,
		Value:   p.parseExpression(),
	}
}

func (p *Parser) parseDestructureTarget() DestructureTarget {
	if p.match(TokenType_Underscore) {
		return DestructureTarget{Label: "_"}
	}

	label := p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
	mutable := p.match(TokenType_Mutable)

	var annotation *TypeAnnotation
	if p.check(TokenType_Label) {
		t := p.parseType()
		annotation = &t
	}

	return p.destructureTarget(VariableReturn{Label: label}, mutable, annotation)
}

func (p *Parser) destructureTarget(target Expr, mutable bool, annotation *TypeAnnotation) DestructureTarget {
	variable, ok := target.(VariableReturn)
	if !ok || (annotation != nil && isRecordAnnotation(*annotation)) {
		p.fail(shared.ErrInvalidAssignment, target)
	}

	return DestructureTarget{
		Label:      variable.Label,
		Mutable:    mutable,
		Annotation: annotation,
	}
}

func (p *Parser) parseExpression() Expr {
	left := p.parseUnary()
	for p.isOperator() {
		operator := p.nextOperator()
		right := p.parseUnary()
		left = Operation{
			OperatorType: operator.Type,
			Left:         left,
			Right:        right,
		}
	}

	return left
}

func (p *Parser) parseUnary() Expr {
	if p.match(TokenType_Not) {
		return Not{
			Value: p.parseUnary(),
		}
	}

	if p.match(TokenType_Spawn) {
		call, ok := p.parsePostfix().(Call)
		if !ok {
			p.fail(shared.ErrSpawnNotCall)
		}
		return Spawn{Call: call}
	}

	return p.parsePostfix()
}

func (p *Parser) parsePostfix() Expr {
	expr := p.parseBase()
	for {
		if next, ok := p.parseAccessOrCall(expr); ok {
			expr = next
			continue
		}

		if p.match(TokenType_With) {
			expr = RecordWith{
				Target: expr,
				Fields: p.parseRecordWithFields(),
			}
			continue
		}

		if p.match(TokenType_Colon) {
			expr = p.parsePipe(expr)
			continue
		}

		if p.match(TokenType_Question) {
			expr = ErrorPropagate{Value: expr}
			continue
		}

		return expr
	}
}

func (p *Parser) parsePipe(subject Expr) Expr {
	if p.match(TokenType_Match) {
		return p.parseMatchArms(subject)
	}

	if p.match(TokenType_Each) {
		index := p.parseBinding()
		p.expect(TokenType_Comma, shared.ErrUnexpectedToken)
		value := p.parseBinding()
		return p.parseEachListBody(index, value, subject)
	}

	target := p.parseBase()
	for {
		next, ok := p.parseAccessOrCall(target)
		if !ok {
			break
		}
		target = next
	}

	piped, ok := pipeIntoLastCall(subject, target)
	if !ok {
		p.fail(shared.ErrPipeTargetNotCall)
	}

	return piped
}

func pipeIntoLastCall(subject Expr, target Expr) (Expr, bool) {
	switch t := target.(type) {
	case Call:
		t.Args = append([]Expr{subject}, t.Args...)
		return t, true
	case FieldAccess:
		inner, ok := pipeIntoLastCall(subject, t.Target)
		t.Target = inner
		return t, ok
	case Index:
		inner, ok := pipeIntoLastCall(subject, t.Target)
		t.Target = inner
		return t, ok
	case Slice:
		inner, ok := pipeIntoLastCall(subject, t.Target)
		t.Target = inner
		return t, ok
	}

	return target, false
}

func (p *Parser) parseAccessOrCall(expr Expr) (Expr, bool) {
	if p.match(TokenType_OpenListIndex) {
		index := p.parseExpression()
		if p.match(TokenType_To) {
			to := p.parseExpression()
			p.expect(TokenType_CloseParan, shared.ErrUnexpectedToken)
			return Slice{
				Target: expr,
				From:   index,
				To:     to,
			}, true
		}

		p.expect(TokenType_CloseParan, shared.ErrUnexpectedToken)
		return Index{
			Target: expr,
			Index:  index,
		}, true
	}

	if p.match(TokenType_Period) {
		return FieldAccess{
			Target: expr,
			Field:  p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value,
		}, true
	}

	if p.match(TokenType_OpenParan) {
		return Call{
			Target: expr,
			Args:   p.parseCallArgs(),
		}, true
	}

	return expr, false
}

func (p *Parser) parseCallArgs() []Expr {
	p.skipNewlines()
	if p.match(TokenType_CloseParan) {
		return nil
	}

	args := []Expr{p.parseExpression()}
	p.skipNewlines()
	for p.match(TokenType_Comma) {
		p.skipNewlines()
		args = append(args, p.parseExpression())
		p.skipNewlines()
	}

	p.expect(TokenType_CloseParan, shared.ErrUnexpectedToken)
	return args
}

func (p *Parser) parseBase() Expr {
	tok := p.next()

	switch tok.Type {
	case TokenType_NumberLiteral:
		return p.parseNumber(tok)
	case TokenType_StringLiteral:
		return StringLiteral{
			Value: tok.Value,
		}
	case TokenType_StringPart:
		return p.parseInterpolatedString(tok)
	case TokenType_BoolTrue:
		return BoolLiteralTrue{}
	case TokenType_BoolFalse:
		return BoolLiteralFalse{}
	case TokenType_Label:
		return VariableReturn{
			Label: tok.Value,
		}
	case TokenType_OpenParan:
		return p.parseParen()
	case TokenType_OpenBracket:
		return BlockDefer{
			Expressions: p.parseStatements(TokenType_CloseBracket),
		}
	case TokenType_OpenBrace:
		return p.parseList()
	case TokenType_Match:
		return p.parseMatch()
	case TokenType_Each:
		return p.parseEach()
	case TokenType_Break:
		return Break{}
	default:
		p.fail(shared.ErrUnexpectedToken, tok.Type)
	}
	return nil
}

func (p *Parser) parseInterpolatedString(part Token) Expr {
	var expr Expr = StringLiteral{Value: part.Value}
	for part.Type == TokenType_StringPart {
		p.skipNewlines()
		value := p.parseExpression()
		p.skipNewlines()
		if !p.check(TokenType_StringPart) && !p.check(TokenType_StringEnd) {
			p.fail(shared.ErrUnexpectedToken, p.peek().Type)
		}

		expr = concatExpr(expr, Call{
			Target: VariableReturn{Label: "tostring"},
			Args:   []Expr{value},
		})

		part = p.next()
		if part.Value != "" {
			expr = concatExpr(expr, StringLiteral{Value: part.Value})
		}
	}

	return expr
}

func concatExpr(left Expr, right Expr) Expr {
	return Operation{
		OperatorType: TokenType_Concat,
		Left:         left,
		Right:        right,
	}
}

func (p *Parser) parseParen() Expr {
	p.skipNewlines()
	if p.check(TokenType_CloseParan) || p.check(TokenType_EOF) || p.check(TokenType_CloseBracket) {
		return BlockEval{
			Expressions: p.parseStatements(TokenType_CloseParan),
		}
	}

	first := p.parseExpression()
	if p.match(TokenType_Comma) {
		return p.parseTuple(first)
	}

	statements := []Expr{p.finishStatement(first)}
	p.endStatement()
	return BlockEval{
		Expressions: append(statements, p.parseStatements(TokenType_CloseParan)...),
	}
}

func (p *Parser) parseTuple(first Expr) Expr {
	values := []Expr{first}
	p.skipNewlines()
	if p.match(TokenType_CloseParan) {
		return TupleLiteral{
			Values: values,
		}
	}

	values = append(values, p.parseExpression())
	p.skipNewlines()
	for p.match(TokenType_Comma) {
		p.skipNewlines()
		values = append(values, p.parseExpression())
		p.skipNewlines()
	}

	p.expect(TokenType_CloseParan, shared.ErrUnexpectedToken)
	return TupleLiteral{
		Values: values,
	}
}

func (p *Parser) parseList() Expr {
	p.skipNewlines()
	first := p.parseExpression()
	if variable, ok := first.(VariableReturn); ok && p.match(TokenType_Equal) {
		return p.parseRecordLiteral(variable.Label)
	}

	if p.match(TokenType_Equal) {
		return p.parseMapLiteral(first)
	}

	values := []Expr{first}
	p.skipNewlines()
	for p.match(TokenType_Comma) {
		p.skipNewlines()
		values = append(values, p.parseExpression())
		p.skipNewlines()
	}

	p.expect(TokenType_CloseBrace, shared.ErrUnexpectedToken)
	return ListLiteral{
		Values: values,
	}
}

func (p *Parser) parseMapLiteral(firstKey Expr) Expr {
	entries := []MapEntry{p.parseMapEntryValue(firstKey)}
	p.skipNewlines()
	for p.match(TokenType_Comma) {
		p.skipNewlines()
		key := p.parseExpression()
		p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
		entries = append(entries, p.parseMapEntryValue(key))
		p.skipNewlines()
	}

	p.expect(TokenType_CloseBrace, shared.ErrUnexpectedToken)
	return MapLiteral{
		Entries: entries,
	}
}

func (p *Parser) parseMapEntryValue(key Expr) MapEntry {
	switch key.(type) {
	case StringLiteral, NumberLiteral, BoolLiteralTrue, BoolLiteralFalse, BlockEval, TupleLiteral:
	default:
		p.fail(shared.ErrMapKeyNotLiteral, fmt.Sprintf("%T", key))
	}

	return MapEntry{
		Key:   key,
		Value: p.parseExpression(),
	}
}

func (p *Parser) parseRecordLiteral(firstName string) Expr {
	fields := []RecordLiteralField{{
		Name:  firstName,
		Value: p.parseExpression(),
	}}
	p.skipNewlines()
	for p.match(TokenType_Comma) {
		p.skipNewlines()
		name := p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
		p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
		fields = append(fields, RecordLiteralField{
			Name:  name,
			Value: p.parseExpression(),
		})
		p.skipNewlines()
	}

	p.expect(TokenType_CloseBrace, shared.ErrUnexpectedToken)
	return RecordLiteral{
		Fields: fields,
	}
}

func (p *Parser) parseRecordWithFields() []RecordWithField {
	p.expect(TokenType_OpenBrace, shared.ErrUnexpectedToken)
	p.skipNewlines()
	fields := []RecordWithField{p.parseRecordWithField()}
	p.skipNewlines()
	for p.match(TokenType_Comma) {
		p.skipNewlines()
		fields = append(fields, p.parseRecordWithField())
		p.skipNewlines()
	}

	p.expect(TokenType_CloseBrace, shared.ErrUnexpectedToken)
	return fields
}

func (p *Parser) parseRecordWithField() RecordWithField {
	path := []string{p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value}
	for p.match(TokenType_Period) {
		path = append(path, p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value)
	}

	p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
	return RecordWithField{
		Path:  path,
		Value: p.parseExpression(),
	}
}

func (p *Parser) parseMatch() Expr {
	var subject Expr
	if !p.check(TokenType_OpenBracket) {
		subject = p.parseExpression()
	}

	return p.parseMatchArms(subject)
}

func (p *Parser) parseMatchArms(subject Expr) Expr {
	p.expect(TokenType_OpenBracket, shared.ErrUnexpectedToken)
	p.skipNewlines()

	var arms []MatchArm
	for !p.match(TokenType_CloseBracket) {
		if len(arms) > 0 && arms[len(arms)-1].Default {
			p.fail(shared.ErrMatchDefaultNotLast)
		}

		arms = append(arms, p.parseMatchArm(subject != nil))
		if !p.check(TokenType_CloseBracket) {
			p.expect(TokenType_Newline, shared.ErrUnexpectedToken)
		}
	}

	if len(arms) == 0 {
		p.fail(shared.ErrMatchNoArms)
	}

	return Match{
		Subject: subject,
		Arms:    arms,
	}
}

func (p *Parser) parseMatchArm(hasSubject bool) MatchArm {
	if p.match(TokenType_Underscore) {
		return MatchArm{
			Default: true,
			Body:    p.parseExpression(),
		}
	}

	if !hasSubject {
		guard := p.parseExpression()
		return MatchArm{
			Pattern: guard,
			Body:    p.parseExpression(),
		}
	}

	switch pattern := p.parseBase().(type) {
	case NumberLiteral, StringLiteral, BoolLiteralTrue, BoolLiteralFalse:
		return MatchArm{
			Pattern: pattern,
			Body:    p.parseExpression(),
		}
	case VariableReturn:
		if p.check(TokenType_Period) {
			return MatchArm{
				Pattern: p.parseEnumCasePattern(pattern),
				Body:    p.parseExpression(),
			}
		}

		t := p.parseType()
		return MatchArm{
			Binding: pattern.Label,
			Type:    &t,
			Body:    p.parseExpression(),
		}
	default:
		p.fail(shared.ErrMatchInvalidPattern, pattern)
	}

	return MatchArm{}
}

func (p *Parser) parseEnumCasePattern(first VariableReturn) Expr {
	var pattern Expr = first
	for range 2 {
		if !p.match(TokenType_Period) {
			break
		}
		pattern = FieldAccess{
			Target: pattern,
			Field:  p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value,
		}
	}

	if _, ok := pattern.(FieldAccess); !ok {
		p.fail(shared.ErrMatchInvalidPattern, first)
	}

	return pattern
}

func (p *Parser) parseEach() Expr {
	first := p.parseBinding()
	if p.match(TokenType_Comma) {
		second := p.parseBinding()
		p.expect(TokenType_In, shared.ErrUnexpectedToken)
		return p.parseEachListBody(first, second, p.parseExpression())
	}

	p.expect(TokenType_In, shared.ErrUnexpectedToken)
	from := p.parseExpression()
	p.expect(TokenType_To, shared.ErrUnexpectedToken)
	to := p.parseExpression()
	return EachRange{
		Value: first,
		From:  from,
		To:    to,
		Body:  p.parseEachBody(),
	}
}

func (p *Parser) parseEachListBody(index string, value string, list Expr) Expr {
	return EachList{
		Index: index,
		Value: value,
		List:  list,
		Body:  p.parseEachBody(),
	}
}

func (p *Parser) parseBinding() string {
	if p.match(TokenType_Underscore) {
		return "_"
	}

	return p.expect(TokenType_Label, shared.ErrUnexpectedToken).Value
}

func (p *Parser) parseEachBody() []Expr {
	p.expect(TokenType_OpenBracket, shared.ErrUnexpectedToken)
	return p.parseStatements(TokenType_CloseBracket)
}

func (p *Parser) parseNumber(tok Token) Expr {
	value, err := strconv.ParseFloat(tok.Value, 64)
	if err != nil {
		p.fail(shared.ErrFailParseNumber, err, tok.Value)
	}

	return NumberLiteral{
		Value: value,
	}
}

func (p *Parser) fail(err error, params ...any) {
	for _, v := range params {
		switch e := v.(type) {
		case error:
			err = fmt.Errorf("%w: %w", err, e)
		default:
			err = fmt.Errorf("%w: %v", err, e)
		}
	}
	panic(shared.ParseError{Err: err})
}

func (p *Parser) peek() Token {
	if p.buffer == nil {
		tok, err := p.lexer.GetToken()
		if err != nil {
			p.fail(shared.ErrFailPeekToken, err)
		}

		p.buffer = &tok
	}

	return *p.buffer
}

func (p *Parser) next() Token {
	tok := p.peek()
	p.buffer = nil
	return tok
}

func (p *Parser) check(t tokenType) bool {
	return p.peek().Type == t
}

func (p *Parser) match(t tokenType) bool {
	if !p.check(t) {
		return false
	}

	p.next()
	return true
}

func (p *Parser) expect(t tokenType, err error, params ...any) Token {
	if !p.check(t) {
		p.fail(fmt.Errorf("%w: expected %s, got %s", err, t.String(), p.peek().Type.String()), params...)
	}

	return p.next()
}

func (p *Parser) skipNewlines() {
	for p.match(TokenType_Newline) {
	}
}

func (p *Parser) isOperator() bool {
	_, ok := validOperationSymbols[p.peek().Type]
	return ok || p.isNegativeNumber()
}

func (p *Parser) isNegativeNumber() bool {
	tok := p.peek()
	return tok.Type == TokenType_NumberLiteral && strings.HasPrefix(tok.Value, "-")
}

func (p *Parser) nextOperator() Token {
	if p.isNegativeNumber() {
		positive := Token{Type: TokenType_NumberLiteral, Value: strings.TrimPrefix(p.peek().Value, "-")}
		p.buffer = &positive
		return Token{Type: TokenType_Hyphen}
	}

	return p.next()
}
