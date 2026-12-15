package qbe

import (
	"fmt"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/ir"
)

type kindEntry struct {
	kind   ir.KindInfo
	params []int
	waited int
}

func (e *emitter) kindIndex(kind ir.KindInfo) int {
	for i, entry := range e.kinds {
		if ir.IsSameKind(entry.kind, kind) {
			return i
		}
	}

	index := len(e.kinds)
	e.kinds = append(e.kinds, kindEntry{kind: kind, waited: index})

	var params []int
	if kind.KindType != ir.Kind_Enum {
		params = make([]int, len(kind.Params))
		for i, param := range kind.Params {
			params[i] = e.kindIndex(param)
		}
	}
	e.kinds[index].params = params

	waitedKind := ir.WaitedKind(kind)
	if !ir.IsSameKind(waitedKind, kind) {
		e.kinds[index].waited = e.kindIndex(waitedKind)
	}

	return index
}

func (e *emitter) kindArg(kind ir.KindInfo) string {
	return fmt.Sprintf("l $tarn_kind_%d", e.kindIndex(kind))
}

func (e *emitter) emitKinds() {
	for i := 0; i < len(e.kinds); i++ {
		entry := e.kinds[i]
		paramsSymbol := "0"
		if len(entry.params) > 0 {
			items := make([]string, len(entry.params))
			for j, param := range entry.params {
				items[j] = fmt.Sprintf("l $tarn_kind_%d", param)
			}
			paramsSymbol = fmt.Sprintf("$tarn_kind_%d_params", i)
			fmt.Fprintf(&e.data, "data %s = align 8 { %s }\n", paramsSymbol, strings.Join(items, ", "))
		}

		fieldsSymbol := "0"
		if len(entry.kind.Params) > 0 {
			items := make([]string, len(entry.kind.Params))
			for j, param := range entry.kind.Params {
				items[j] = "l " + e.stringSymbol(param.FieldName)
			}
			fieldsSymbol = fmt.Sprintf("$tarn_kind_%d_fields", i)
			fmt.Fprintf(&e.data, "data %s = align 8 { %s }\n", fieldsSymbol, strings.Join(items, ", "))
		}

		fmt.Fprintf(&e.data, "data $tarn_kind_%d = align 8 { l %d, l %s, l %d, l %s, l %s, l $tarn_kind_%d }\n",
			i, int(entry.kind.KindType), e.stringSymbol(entry.kind.KindName), len(entry.kind.Params), paramsSymbol, fieldsSymbol, entry.waited)
	}
}

func (e *emitter) stringSymbol(value string) string {
	if symbol, ok := e.stringSymbols[value]; ok {
		return symbol
	}

	symbol := fmt.Sprintf("$tarn_str_%d", len(e.stringSymbols))
	e.stringSymbols[value] = symbol

	items := []string{fmt.Sprintf("l %d", len(value))}
	if len(value) > 0 {
		bytes := make([]string, len(value))
		for i := range len(value) {
			bytes[i] = fmt.Sprint(value[i])
		}
		items = append(items, "b "+strings.Join(bytes, " "))
	}
	fmt.Fprintf(&e.data, "data %s = align 8 { %s }\n", symbol, strings.Join(items, ", "))
	return symbol
}
