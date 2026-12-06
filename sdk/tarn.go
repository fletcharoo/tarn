package sdk

import "github.com/fletcharoo/tarn/internal/frontend"

func Run(input string) (any, error) {
	lexer := frontend.NewLexer(input)
	parser := frontend.NewParser(lexer)
	block, err := parser.Parse()
	if err != nil {
		return nil, err
	}
	program, err := frontend.Compile(block)
	if err != nil {
		return nil, err
	}
	if err := program.Validate(); err != nil {
		return nil, err
	}
	return program.Run(), nil
}
