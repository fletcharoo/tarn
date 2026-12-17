package lsp

import (
	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

const (
	tokenTypeKeyword = iota
	tokenTypeString
	tokenTypeNumber
	tokenTypeComment
	tokenTypeOperator
	tokenTypeFunction
	tokenTypeVariable
	tokenTypeType
	tokenTypeEnumMember
	tokenTypeParameter
	tokenTypeProperty
	tokenTypeNamespace
)

var semanticTokenTypes = []string{
	"keyword",
	"string",
	"number",
	"comment",
	"operator",
	"function",
	"variable",
	"type",
	"enumMember",
	"parameter",
	"property",
	"namespace",
}

type declaration struct {
	label    string
	position shared.Position
}

type fieldDeclaration struct {
	label    string
	position shared.Position
	record   string
}

type symbols struct {
	decls     []declaration
	fields    []fieldDeclaration
	declTypes map[int]string
	typeNames map[string]bool
}

type symbolCollector struct {
	index   *sourceIndex
	symbols *symbols
	scopes  []map[string]declaration
}

func collectSymbols(content string) *symbols {
	index := newSourceIndex(content)
	result := &symbols{
		declTypes: map[int]string{},
		typeNames: map[string]bool{},
	}
	program, err := frontend.Parse(frontend.NewLexer(content))
	if err != nil {
		return result
	}
	c := &symbolCollector{
		index:   index,
		symbols: result,
	}
	c.pushScope()
	for _, expr := range program.Expressions {
		c.walk(expr)
	}
	return result
}

func (c *symbolCollector) pushScope() {
	c.scopes = append(c.scopes, map[string]declaration{})
}

func (c *symbolCollector) popScope() {
	c.scopes = c.scopes[:len(c.scopes)-1]
}

func (c *symbolCollector) lookup(label string) (declaration, bool) {
	for i := len(c.scopes) - 1; i >= 0; i-- {
		if decl, ok := c.scopes[i][label]; ok {
			return decl, true
		}
	}
	return declaration{}, false
}

func (c *symbolCollector) declare(label string, position shared.Position, semType string) {
	if label == "" || label == "_" {
		return
	}
	decl := declaration{label: label, position: position}
	c.symbols.decls = append(c.symbols.decls, decl)
	c.scopes[len(c.scopes)-1][label] = decl
	if semType != "" {
		c.symbols.declTypes[c.index.internalOffset(position)] = semType
	}
}

func (c *symbolCollector) declareType(label string, position shared.Position) {
	c.symbols.typeNames[label] = true
	c.declare(label, position, "type")
}

func (c *symbolCollector) updateOrDeclare(label string, position shared.Position, semType string) {
	if _, ok := c.lookup(label); ok {
		return
	}
	c.declare(label, position, semType)
}

func (c *symbolCollector) walk(expr frontend.Expr) {
	if expr == nil {
		return
	}

	switch e := expr.(type) {
	case frontend.BlockEval:
		c.pushScope()
		for _, inner := range e.Expressions {
			c.walk(inner)
		}
		c.popScope()
	case frontend.BlockDefer:
		c.pushScope()
		for _, inner := range e.Expressions {
			c.walk(inner)
		}
		c.popScope()
	case frontend.Lambda:
		c.walk(e.Body)
	case frontend.VariableAssign:
		isFunction := e.Annotation != nil && len(e.Annotation.Outputs) != 0
		semType := "variable"
		if isFunction {
			semType = "function"
		}
		if e.Value == nil {
			c.updateOrDeclare(e.Label, e.Position, semType)
			return
		}
		if _, isBlock := e.Value.(frontend.BlockDefer); isBlock {
			c.updateOrDeclare(e.Label, e.Position, semType)
			c.walk(e.Value)
			return
		}
		c.walk(e.Value)
		c.updateOrDeclare(e.Label, e.Position, semType)
	case frontend.DestructureAssign:
		c.walk(e.Value)
		for _, target := range e.Targets {
			if target.Field != nil {
				c.walk(*target.Field)
				continue
			}
			if target.Label == "_" {
				continue
			}
			c.updateOrDeclare(target.Label, e.Position, "variable")
		}
	case frontend.RecordDefinition:
		c.declareType(e.Label, e.Position)
		for _, field := range e.Fields {
			if field.Embedded {
				continue
			}
			c.symbols.fields = append(c.symbols.fields, fieldDeclaration{
				label:    field.Name,
				position: field.Position,
				record:   e.Label,
			})
			c.symbols.declTypes[c.index.internalOffset(field.Position)] = "property"
			if field.Default != nil {
				c.walk(field.Default)
			}
		}
	case frontend.EnumDefinition:
		c.declareType(e.Label, e.Position)
	case frontend.MethodDefinition:
		record := ""
		if len(e.Annotation.Inputs) != 0 {
			record = e.Annotation.Inputs[0].Type.Name
		}
		c.symbols.fields = append(c.symbols.fields, fieldDeclaration{
			label:    e.Label,
			position: e.Position,
			record:   record,
		})
		c.symbols.declTypes[c.index.internalOffset(e.Position)] = "function"
		c.walk(e.Body)
	case frontend.UseModule:
		c.updateOrDeclare(e.Label, e.Position, "namespace")
	case frontend.Operation:
		c.walk(e.Left)
		c.walk(e.Right)
	case frontend.Not:
		c.walk(e.Value)
	case frontend.ListLiteral:
		for _, value := range e.Values {
			c.walk(value)
		}
	case frontend.TupleLiteral:
		for _, value := range e.Values {
			c.walk(value)
		}
	case frontend.MapLiteral:
		for _, entry := range e.Entries {
			c.walk(entry.Key)
			c.walk(entry.Value)
		}
	case frontend.Index:
		c.walk(e.Target)
		c.walk(e.Index)
	case frontend.IndexSet:
		c.walk(e.Target)
		c.walk(e.Index)
		c.walk(e.Value)
	case frontend.Slice:
		c.walk(e.Target)
		c.walk(e.From)
		c.walk(e.To)
	case frontend.Match:
		c.walk(e.Subject)
		for _, arm := range e.Arms {
			c.pushScope()
			if arm.Binding != "" {
				c.declare(arm.Binding, arm.Position, "variable")
			}
			c.walk(arm.Body)
			c.popScope()
		}
	case frontend.EachList:
		c.walk(e.List)
		c.pushScope()
		for _, inner := range e.Body {
			c.walk(inner)
		}
		c.popScope()
	case frontend.EachRange:
		c.walk(e.From)
		c.walk(e.To)
		c.pushScope()
		for _, inner := range e.Body {
			c.walk(inner)
		}
		c.popScope()
	case frontend.While:
		c.walk(e.Condition)
		c.pushScope()
		for _, inner := range e.Body {
			c.walk(inner)
		}
		c.popScope()
	case frontend.RecordLiteral:
		for _, field := range e.Fields {
			c.walk(field.Value)
		}
	case frontend.FieldAccess:
		c.walk(e.Target)
	case frontend.FieldSet:
		c.walk(e.Target)
		c.walk(e.Value)
	case frontend.RecordWith:
		c.walk(e.Target)
		for _, field := range e.Fields {
			c.walk(field.Value)
		}
	case frontend.Call:
		c.walk(e.Target)
		for _, arg := range e.Args {
			c.walk(arg)
		}
	case frontend.MethodCall:
		c.walk(e.Receiver)
		for _, arg := range e.Args {
			c.walk(arg)
		}
	case frontend.ErrorPropagate:
		c.walk(e.Value)
	case frontend.When:
		c.walk(e.Condition)
		c.walk(e.Value)
	case frontend.Spawn:
		c.walk(e.Call)
	case frontend.ExternFunction, frontend.ExternError, frontend.Break,
		frontend.NumberLiteral, frontend.StringLiteral,
		frontend.BoolLiteralTrue, frontend.BoolLiteralFalse,
		frontend.VariableReturn:
		return
	}
}
