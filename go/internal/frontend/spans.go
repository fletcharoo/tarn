package frontend

type TokenSpan struct {
	Token Token
	Start int
	End   int
}

func LexSpans(input string) ([]TokenSpan, error) {
	lexer := NewLexer(input)
	var spans []TokenSpan
	var firstErr error
	for {
		token, err := lexer.GetToken()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			if lexer.index >= len(lexer.input) {
				break
			}
			lexer.index++
			continue
		}

		start := lexer.tokenStart
		end := lexer.index
		if end < start {
			end = start
		}
		spans = append(spans, TokenSpan{Token: token, Start: start, End: end})
		if token.Type == TokenType_EOF {
			break
		}
	}

	return spans, firstErr
}
