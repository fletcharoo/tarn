package sdk

import "github.com/fletcharoo/tarn/internal/frontend"

func Run(input string) (any, error) {
	lexer := frontend.NewLexer(input)
	block, err := frontend.Parse(lexer)
	if err != nil {
		return nil, err
	}
	program, err := frontend.Compile(block)
	if err != nil {
		return nil, err
	}
	program.Preprocess()
	if err := program.Validate(); err != nil {
		return nil, err
	}
	return program.Run(), nil
}
